// SPDX-License-Identifier: MIT
// Version: 1.0.0

package configmanager

import (
	"context"

	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
)

type profileRepository struct{ manager ConfigManager }

// NewProfileRepository adapts filesystem configuration storage to the application port.
func NewProfileRepository(manager ConfigManager) application.ProfileRepository {
	return &profileRepository{manager: manager}
}

func (r *profileRepository) ListProfiles(ctx context.Context) ([]domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r.manager.GetConfigurations()
}

func (r *profileRepository) GetProfile(ctx context.Context, name string) (domain.Profile, error) {
	if err := ctx.Err(); err != nil {
		return domain.Profile{}, err
	}
	return r.manager.GetConfiguration(name)
}

func (r *profileRepository) CreateProfile(ctx context.Context, profile domain.Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.manager.AddConfiguration(profile)
}

func (r *profileRepository) UpdateProfile(ctx context.Context, profile domain.Profile) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.manager.UpdateConfiguration(profile)
}

func (r *profileRepository) DeleteProfile(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return r.manager.RemoveConfiguration(name)
}
