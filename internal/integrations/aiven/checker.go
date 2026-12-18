package aiven

import (
	"errors"
	"fmt"

	"github.com/sebx771/monitor-bot/internal/logger"
)

type ProjectServices struct {
	Project  string
	Services []Service
}

type AivenChecker struct {
	client *Client
	log    *logger.Logger
}

func NewChecker(client *Client, log *logger.Logger) *AivenChecker {
	if log == nil {
		log = logger.NewLogger("AIVEN")
	}

	return &AivenChecker{
		client: client,
		log:    log,
	}
}

// Check discovers all projects for the token, reviews each project's services,
// and starts the ones that are off. Errors in one project or service do not stop checking the rest.
func (c *AivenChecker) Check() ([]ProjectServices, error) {
	projects, err := c.client.ListProjects()
	if err != nil {
		return nil, fmt.Errorf("error listing Aiven projects: %w", err)
	}

	var results []ProjectServices
	var errs []error

	for _, project := range projects {
		services, err := c.client.GetServices(project.Name)
		if err != nil {
			c.log.Error(
				"error getting Aiven services",
				"project", project.Name,
				"error", err,
			)
			errs = append(errs, fmt.Errorf("project %s: %w", project.Name, err))
			continue
		}

		for _, service := range services {
			c.log.Info("service checked", "project", project.Name, "service", service.Name, "state", service.State)

			if service.State != "POWEROFF" {
				continue
			}

			c.log.Info("starting service", "project", project.Name, "service", service.Name)

			if err := c.client.StartService(project.Name, service); err != nil {
				c.log.Error(
					"error starting service",
					"project", project.Name,
					"service", service.Name,
					"error", err,
				)
				continue
			}
		}

		results = append(results, ProjectServices{
			Project:  project.Name,
			Services: services,
		})
	}

	return results, errors.Join(errs...)
}
