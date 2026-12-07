// SPDX-License-Identifier: MIT
// Version: 1.0.0

package application

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

// ListProfiles returns saved profiles through the repository port.
func (s *Service) ListProfiles(ctx context.Context) ([]domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.profiles.ListProfiles(ctx)
}

// GetProfile returns one saved profile through the repository port.
func (s *Service) GetProfile(ctx context.Context, name string) (domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return domain.Profile{}, err
	}
	profile, err := s.profiles.GetProfile(ctx, name)
	return profile, translateProfileError(err, name)
}

// AddProfile validates and creates a profile without replacing an existing one.
func (s *Service) AddProfile(ctx context.Context, profile domain.Profile) error {
	return s.withProfileLock(ctx, profile.Name, func() error { return s.createProfile(ctx, profile) })
}

// UpdateProfile replaces profile data only when no tunnel uses that profile.
func (s *Service) UpdateProfile(ctx context.Context, profile domain.Profile) error {
	return s.withProfileLock(ctx, profile.Name, func() error { return s.updateProfile(ctx, profile) })
}

// DeleteProfile removes a profile only when it has no active tunnel.
func (s *Service) DeleteProfile(ctx context.Context, name string) error {
	return s.withProfileLock(ctx, name, func() error { return s.deleteProfile(ctx, name) })
}

func (s *Service) createProfile(ctx context.Context, profile domain.Profile) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	return translateProfileError(s.profiles.CreateProfile(ctx, profile), profile.Name)
}

func (s *Service) updateProfile(ctx context.Context, profile domain.Profile) error {
	if err := profile.Validate(); err != nil {
		return err
	}
	if err := s.rejectActiveProfile(ctx, profile.Name); err != nil {
		return err
	}
	return translateProfileError(s.profiles.UpdateProfile(ctx, profile), profile.Name)
}

func (s *Service) deleteProfile(ctx context.Context, name string) error {
	if err := s.rejectActiveProfile(ctx, name); err != nil {
		return err
	}
	if err := translateProfileError(s.profiles.DeleteProfile(ctx, name), name); err != nil {
		return err
	}
	if s.isPendingRestore(name) {
		s.removePendingRestore(name)
		return s.PersistTunnels(ctx)
	}
	return nil
}

func (s *Service) rejectActiveProfile(ctx context.Context, name string) error {
	port, active, err := s.activeProfilePort(ctx, name)
	if err != nil || !active {
		return err
	}
	return &ProfileActiveError{Port: port}
}

func translateProfileError(err error, name string) error {
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %q", ErrProfileAlreadyExists, name)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %q", ErrProfileNotFound, name)
	}
	return err
}

func (s *Service) withProfileLock(ctx context.Context, name string, operation func() error) error {
	release, err := s.locks.acquire(ctx, name)
	if err != nil {
		return err
	}
	defer release()
	return operation()
}
