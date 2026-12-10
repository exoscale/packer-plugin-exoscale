package exoscale

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/packer"

	egoscale "github.com/exoscale/egoscale/v2"
	egoscalev3 "github.com/exoscale/egoscale/v3"

	"github.com/exoscale/packer-plugin-exoscale/internal/registration"
)

type stepRegisterTemplate struct {
	builder *Builder
}

func (s *stepRegisterTemplate) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	var (
		snapshotChecksum = state.Get("snapshot_checksum").(string)
		snapshotURL      = state.Get("snapshot_url").(string)
		ui               = state.Get("ui").(packer.Ui)
		templates        = state.Get("templates").([]*egoscale.Template)

		config       = s.builder.config
		registerZone = config.TemplateZones[0]
	)

	ui.Say(fmt.Sprintf("Registering compute instance template (in %s)", registerZone))

	template, err := s.register(ctx, registerZone, egoscalev3.RegisterTemplateRequest{
		ApplicationConsistentSnapshotEnabled: config.TemplateApplicationConsistentSnapshotEnabled,
		BootMode:                             egoscalev3.RegisterTemplateRequestBootMode(config.TemplateBootMode),
		Build:                                config.TemplateBuild,
		Checksum:                             snapshotChecksum,
		DefaultUser:                          config.TemplateUsername,
		Description:                          config.TemplateDescription,
		Maintainer:                           config.TemplateMaintainer,
		Name:                                 config.TemplateName,
		PasswordEnabled:                      egoscalev3.Bool(!config.TemplateDisablePassword),
		SSHKeyEnabled:                        egoscalev3.Bool(!config.TemplateDisableSSHKey),
		URL:                                  snapshotURL,
		Version:                              config.TemplateVersion,
	})
	if err != nil {
		ui.Error(fmt.Sprintf("Unable to register compute instance template: %v", err))
		return multistep.ActionHalt
	}

	templates = append(templates, template)
	state.Put("templates", templates)

	return multistep.ActionContinue
}

func (s *stepRegisterTemplate) Cleanup(_ multistep.StateBag) {}

func (s *stepRegisterTemplate) register(ctx context.Context, zone string, req egoscalev3.RegisterTemplateRequest) (*egoscale.Template, error) {
	timeout := time.Duration(s.builder.config.APITimeout) * time.Second
	id, err := registration.Register(ctx, s.builder.registration, req, timeout)
	if err != nil {
		return nil, err
	}

	return s.builder.exo.GetTemplate(ctx, zone, id)
}
