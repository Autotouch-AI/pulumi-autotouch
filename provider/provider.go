// Package provider implements the official Pulumi native provider for Autotouch AI (https://www.autotouch.ai).
package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	autotouch "github.com/Autotouch-AI/autotouch-go"
	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi-go-provider/middleware/schema"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
)

const (
	Name    = "autotouch"
	Version = "0.1.0"
)

// Config holds provider-level configuration for the Autotouch AI REST API.
type Config struct {
	APIKey  string `pulumi:"apiKey,optional" provider:"secret"`
	BaseURL string `pulumi:"baseUrl,optional"`
}

func (c *Config) Annotate(a infer.Annotator) {
	a.Describe(&c.APIKey, "Autotouch Developer API key. Falls back to the AUTOTOUCH_API_KEY environment variable.")
	a.Describe(&c.BaseURL, "Optional Autotouch API base URL override (default: https://app.autotouch.ai/api). Falls back to AUTOTOUCH_BASE_URL.")
	a.SetDefault(&c.APIKey, "", "AUTOTOUCH_API_KEY")
	a.SetDefault(&c.BaseURL, "https://app.autotouch.ai/api", "AUTOTOUCH_BASE_URL")
}

type userAgentTransport struct {
	base      http.RoundTripper
	userAgent string
}

func (t *userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("User-Agent", t.userAgent)
	return t.base.RoundTrip(clone)
}

func newClient(ctx context.Context) (*autotouch.Client, error) {
	cfg := infer.GetConfig[Config](ctx)
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(os.Getenv("AUTOTOUCH_API_KEY"))
	}
	if apiKey == "" {
		return nil, fmt.Errorf("autotouch API key is required: set autotouch:apiKey config or AUTOTOUCH_API_KEY")
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = strings.TrimSpace(os.Getenv("AUTOTOUCH_BASE_URL"))
	}

	httpClient := &http.Client{
		Timeout: autotouch.DefaultTimeout,
		Transport: &userAgentTransport{
			base:      http.DefaultTransport,
			userAgent: fmt.Sprintf("pulumi-autotouch/%s", Version),
		},
	}

	opts := []autotouch.Option{autotouch.WithHTTPClient(httpClient)}
	if baseURL != "" {
		opts = append(opts, autotouch.WithBaseURL(baseURL))
	}
	return autotouch.NewClient(apiKey, opts...)
}

// Lead manages a B2B lead record in Autotouch AI.
type Lead struct{}

type LeadArgs struct {
	Email         string `pulumi:"email"`
	FirstName     string `pulumi:"firstName,optional"`
	LastName      string `pulumi:"lastName,optional"`
	Title         string `pulumi:"title,optional"`
	CompanyName   string `pulumi:"companyName,optional"`
	CompanyDomain string `pulumi:"companyDomain,optional"`
	LinkedInURL   string `pulumi:"linkedinUrl,optional"`
}

func (a *LeadArgs) Annotate(an infer.Annotator) {
	an.Describe(&a.Email, "Primary business email address of the lead.")
	an.Describe(&a.FirstName, "Lead first name.")
	an.Describe(&a.LastName, "Lead last name.")
	an.Describe(&a.Title, "Job title of the lead.")
	an.Describe(&a.CompanyName, "Company name associated with the lead.")
	an.Describe(&a.CompanyDomain, "Company web domain associated with the lead.")
	an.Describe(&a.LinkedInURL, "LinkedIn profile URL for the lead.")
}

type LeadState struct {
	LeadArgs
	LeadID string `pulumi:"leadId"`
}

func (Lead) Create(ctx context.Context, name string, input LeadArgs, preview bool) (string, LeadState, error) {
	state := LeadState{LeadArgs: input}
	if preview {
		return name, state, nil
	}
	client, err := newClient(ctx)
	if err != nil {
		return "", state, err
	}
	resp, err := client.Leads.Create(ctx, &autotouch.CreateLeadRequest{
		Email:         input.Email,
		FirstName:     input.FirstName,
		LastName:      input.LastName,
		Title:         input.Title,
		CompanyName:   input.CompanyName,
		CompanyDomain: input.CompanyDomain,
		LinkedInURL:   input.LinkedInURL,
	})
	if err != nil {
		return "", state, err
	}
	state.LeadID = resp.ID
	return resp.ID, state, nil
}

func (Lead) Read(ctx context.Context, id string, inputs LeadArgs, state LeadState) (string, LeadArgs, LeadState, error) {
	client, err := newClient(ctx)
	if err != nil {
		return id, inputs, state, err
	}
	resp, err := client.Leads.Get(ctx, id)
	if err != nil {
		return id, inputs, state, err
	}
	state.LeadID = resp.ID
	if resp.Email != "" {
		state.Email = resp.Email
	}
	return id, state.LeadArgs, state, nil
}

func (Lead) Delete(ctx context.Context, id string, state LeadState) error {
	client, err := newClient(ctx)
	if err != nil {
		return err
	}
	_, err = client.Leads.Delete(ctx, id)
	return err
}

// Company manages a B2B company record in Autotouch AI.
type Company struct{}

type CompanyArgs struct {
	Name        string `pulumi:"name"`
	Domain      string `pulumi:"domain,optional"`
	Industry    string `pulumi:"industry,optional"`
	LinkedInURL string `pulumi:"linkedinUrl,optional"`
	Location    string `pulumi:"location,optional"`
}

func (a *CompanyArgs) Annotate(an infer.Annotator) {
	an.Describe(&a.Name, "Display name of the company.")
	an.Describe(&a.Domain, "Primary web domain of the company (for example, acme.com).")
	an.Describe(&a.Industry, "Industry classification.")
	an.Describe(&a.LinkedInURL, "Company LinkedIn page URL.")
	an.Describe(&a.Location, "Company headquarters location.")
}

type CompanyState struct {
	CompanyArgs
	CompanyID string `pulumi:"companyId"`
}

func (Company) Create(ctx context.Context, name string, input CompanyArgs, preview bool) (string, CompanyState, error) {
	state := CompanyState{CompanyArgs: input}
	if preview {
		return name, state, nil
	}
	client, err := newClient(ctx)
	if err != nil {
		return "", state, err
	}
	resp, err := client.Companies.Create(ctx, &autotouch.CreateCompanyRequest{
		Name:        input.Name,
		Domain:      input.Domain,
		Industry:    input.Industry,
		LinkedInURL: input.LinkedInURL,
		Location:    input.Location,
	})
	if err != nil {
		return "", state, err
	}
	state.CompanyID = resp.ID
	return resp.ID, state, nil
}

func (Company) Read(ctx context.Context, id string, inputs CompanyArgs, state CompanyState) (string, CompanyArgs, CompanyState, error) {
	client, err := newClient(ctx)
	if err != nil {
		return id, inputs, state, err
	}
	resp, err := client.Companies.Get(ctx, id)
	if err != nil {
		return id, inputs, state, err
	}
	state.CompanyID = resp.ID
	if resp.Name != "" {
		state.Name = resp.Name
	}
	return id, state.CompanyArgs, state, nil
}

func (Company) Delete(ctx context.Context, id string, state CompanyState) error {
	client, err := newClient(ctx)
	if err != nil {
		return err
	}
	_, err = client.Companies.Delete(ctx, id)
	return err
}

// CheckAuth verifies the configured Autotouch Developer API key and returns granted scopes.
type CheckAuth struct{}

type CheckAuthArgs struct{}

type CheckAuthResult struct {
	OK             bool     `pulumi:"ok"`
	OrganizationID string   `pulumi:"organizationId"`
	GrantedScopes  []string `pulumi:"grantedScopes"`
}

func (CheckAuth) Call(ctx context.Context, _ CheckAuthArgs) (CheckAuthResult, error) {
	client, err := newClient(ctx)
	if err != nil {
		return CheckAuthResult{}, err
	}
	resp, err := client.Auth.Check(ctx)
	if err != nil {
		return CheckAuthResult{}, err
	}
	return CheckAuthResult{
		OK:             resp.OK,
		OrganizationID: resp.OrganizationID,
		GrantedScopes:  resp.GrantedScopes,
	}, nil
}

// Provider returns the configured Pulumi provider instance for Autotouch AI.
func Provider() p.Provider {
	return infer.Provider(infer.Options{
		Metadata: schema.Metadata{
			DisplayName:       "Autotouch AI",
			Description:       "A Pulumi provider for managing B2B leads, companies, and API authentication in Autotouch AI (https://www.autotouch.ai).",
			Keywords:          []string{"autotouch", "sales", "outbound", "crm", "category/utility"},
			Homepage:          "https://www.autotouch.ai",
			License:           "MIT",
			Repository:        "https://github.com/Autotouch-AI/pulumi-autotouch",
			LogoURL:           "https://raw.githubusercontent.com/Autotouch-AI/pulumi-autotouch/main/docs/logo.svg",
			PluginDownloadURL: "github://api.github.com/Autotouch-AI",
			Publisher:         "Autotouch AI",
		},
		Resources: []infer.InferredResource{
			infer.Resource[Lead, LeadArgs, LeadState](),
			infer.Resource[Company, CompanyArgs, CompanyState](),
		},
		Functions: []infer.InferredFunction{
			infer.Function[CheckAuth, CheckAuthArgs, CheckAuthResult](),
		},
		Config: infer.Config[Config](),
		ModuleMap: map[tokens.ModuleName]tokens.ModuleName{
			"provider": "index",
		},
	})
}
