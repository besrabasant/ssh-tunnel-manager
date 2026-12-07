// SPDX-License-Identifier: MIT
// Version: 1.0.0

package tasks

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/besrabasant/ssh-tunnel-manager/config"
	"github.com/besrabasant/ssh-tunnel-manager/internal/application"
	"github.com/besrabasant/ssh-tunnel-manager/internal/domain"
	pb "github.com/besrabasant/ssh-tunnel-manager/rpc"
	"github.com/besrabasant/ssh-tunnel-manager/utils"
	"github.com/lithammer/fuzzysearch/fuzzy"
)

func ListConfigurationTask(ctx context.Context, req *pb.ListConfigurationsRequest, app application.TunnelApplication) (*pb.ListConfigurationsResponse, error) {
	cfgs, err := app.ListProfiles(ctx)
	if err != nil {
		return &pb.ListConfigurationsResponse{Result: "\nError while reading configurations found\n"}, nil
	}

	if len(cfgs) == 0 {
		return &pb.ListConfigurationsResponse{Result: "\nNo configurations found\n"}, nil
	}

	// The user can filter for certain entries using Fuzzy matching.
	searchPattern := listSearchPattern(req)

	if searchPattern != "" {
		cfgs = filterProfiles(cfgs, searchPattern)
	}

	if len(cfgs) == 0 {
		return &pb.ListConfigurationsResponse{
			Result: fmt.Sprintf("\nNo configurations found with search pattern \"%s\" \n", searchPattern),
		}, nil
	}

	var output strings.Builder

	output.WriteString("\n")

	for i := range cfgs {

		if i != 0 {
			output.WriteString("\n")
		}

		// config is prented without a new line at its end.
		writeConfigToOutput(&output, cfgs[i])
		output.WriteString("\n")
	}

	configs := make([]*pb.TunnelConfig, 0, len(cfgs))
	for i := range cfgs {
		configs = append(configs, profileToRPC(cfgs[i]))
	}

	return &pb.ListConfigurationsResponse{Result: output.String(), Configs: configs}, nil
}

func listSearchPattern(req *pb.ListConfigurationsRequest) string {
	if req == nil {
		return ""
	}
	return req.SearchPattern
}

func filterProfiles(profiles []domain.Profile, pattern string) []domain.Profile {
	filtered := make([]domain.Profile, 0, len(profiles))
	for _, profile := range profiles {
		if fuzzy.Match(strings.ToLower(pattern), strings.ToLower(profile.Name)) {
			filtered = append(filtered, profile)
		}
	}
	return filtered
}

func writeConfigToOutput(out *strings.Builder, entry domain.Profile) {
	nameAndDesc := entry.Name
	if strings.TrimSpace(entry.Description) != "" {
		nameAndDesc += " (" + entry.Description + ")"
	}
	localPort := utils.IntToString(entry.LocalPort)
	localPortDisplay := localPort
	if localPortDisplay == "" {
		localPortDisplay = "auto"
	}
	localAddress := "auto"
	if localPort != "" {
		localAddress = config.DefaultLocalHost + ":" + localPort
	}
	out.WriteString(fmt.Sprintf(":%s\n", localPortDisplay))
	out.WriteString(fmt.Sprintf("- Connection:                  %s\n", nameAndDesc))
	remoteAddress := net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))
	out.WriteString(fmt.Sprintf("- Remote Address:              %s\n", remoteAddress))
	out.WriteString(fmt.Sprintf("- Local Address:               %s\n", localAddress))
	out.WriteString(fmt.Sprintf("- SSH server:                  %s\n", entry.Server))
	out.WriteString(fmt.Sprintf("- User:                        %s\n", entry.User))
	out.WriteString(fmt.Sprintf("- Private key:                 %s", entry.KeyFile))
	if entry.KeyPassphraseRef != "" {
		out.WriteString("\n- Key passphrase:              system keyring")
	}
}

func writeConfigToOutputLegacy(out *strings.Builder, entry domain.Profile) {
	template := `%s
  - SSH server:  		%s
  - User:        		%s
  - Private key: 		%s
  - Remote:      		%s
  - Default Local Port:		%s`
	nameAndDesc := utils.Bold(entry.Name)
	remoteAddress := net.JoinHostPort(strings.Trim(entry.RemoteHost, "[]"), strconv.Itoa(entry.RemotePort))
	if entry.KeyPassphraseRef != "" {
		template += "\n  - Key passphrase:              system keyring"
	}
	if strings.TrimSpace(entry.Description) != "" {
		nameAndDesc += " " + "(" + entry.Description + ")"
	}
	out.Write([]byte(
		fmt.Sprintf(
			template,
			nameAndDesc,
			entry.Server,
			entry.User,
			entry.KeyFile,
			remoteAddress,
			utils.IntToString(entry.LocalPort),
		)))
}
