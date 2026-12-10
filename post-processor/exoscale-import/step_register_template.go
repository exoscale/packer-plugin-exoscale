package exoscaleimport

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
	postProcessor *PostProcessor
}

func (s *stepRegisterTemplate) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {
	var (
		imageURL      = state.Get("image_url").(string)
		imageChecksum = state.Get("image_checksum").(string)
		ui            = state.Get("ui").(packer.Ui)
		templates     = state.Get("templates").([]*egoscale.Template)

		config       = s.postProcessor.config
		registerZone = config.TemplateZones[0]
	)

	ui.Say(fmt.Sprintf("Registering compute instance template (in %s)", registerZone))

	template, err := s.register(ctx, registerZone, egoscalev3.RegisterTemplateRequest{
		ApplicationConsistentSnapshotEnabled: config.TemplateApplicationConsistentSnapshotEnabled,
		BootMode:                             egoscalev3.RegisterTemplateRequestBootMode(config.TemplateBootMode),
		Build:                                config.TemplateBuild,
		Checksum:                             imageChecksum,
		DefaultUser:                          config.TemplateUsername,
		Description:                          config.TemplateDescription,
		Maintainer:                           config.TemplateMaintainer,
		Name:                                 config.TemplateName,
		PasswordEnabled:                      egoscalev3.Bool(!config.TemplateDisablePassword),
		SSHKeyEnabled:                        egoscalev3.Bool(!config.TemplateDisableSSHKey),
		URL:                                  imageURL,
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
	timeout := time.Duration(s.postProcessor.config.APITimeout) * time.Second
	id, err := registration.Register(ctx, s.postProcessor.registration, req, timeout)
	if err != nil {
		return nil, err
	}

	return s.postProcessor.exo.GetTemplate(ctx, zone, id)
}
