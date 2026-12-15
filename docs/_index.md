---
title: Autotouch AI
meta_desc: Use the Pulumi Autotouch AI provider to manage B2B leads, companies, and API authentication as code.
layout: package
---

The Autotouch AI provider for Pulumi lets you manage [Autotouch AI](https://www.autotouch.ai) B2B leads, companies, and workspace authentication checks declaratively in your Pulumi programs.

Autotouch is the AI-first sales engagement platform for growing sales teams. AI agents research accounts, find verified emails and mobiles, build sequences, and queue parallel-dialer calls while reps approve every message before it goes out.

## Installation

Install the provider directly from GitHub using the Pulumi CLI:

```bash
pulumi package add github.com/Autotouch-AI/pulumi-autotouch@v0.1.0
```

## Configuration

Generate a scoped Developer API Key in [Autotouch](https://app.autotouch.ai) (**Settings -> Developer API Keys**). See the [Autotouch REST API Quickstart](https://www.autotouch.ai/docs/api/quickstart) for required scopes (`leads:read`, `leads:write`, `companies:read`, `companies:write`).

Configure the API key as a Pulumi secret or via the `AUTOTOUCH_API_KEY` environment variable:

```bash
pulumi config set --secret autotouch:apiKey "your-api-key"
```

| Config Key | Environment Variable | Description |
| --- | --- | --- |
| `autotouch:apiKey` | `AUTOTOUCH_API_KEY` | Scoped Autotouch Developer API key (required). |
| `autotouch:baseUrl` | `AUTOTOUCH_BASE_URL` | Optional API base URL override (default: `https://app.autotouch.ai/api`). |

## Example Usage

{{< chooser language "typescript,python,go,yaml" >}}
{{% choosable language typescript %}}

```typescript
import * as autotouch from "@autotouch/pulumi-autotouch";

const company = new autotouch.Company("acme", {
    name: "Acme Corp",
    domain: "acme.com",
    industry: "Software",
});

const lead = new autotouch.Lead("jane-doe", {
    email: "jane@acme.com",
    firstName: "Jane",
    lastName: "Doe",
    title: "VP of Sales",
    companyName: company.name,
});

export const leadId = lead.leadId;
```

{{% /choosable %}}
{{% choosable language python %}}

```python
import pulumi
import pulumi_autotouch as autotouch

company = autotouch.Company(
    "acme",
    name="Acme Corp",
    domain="acme.com",
    industry="Software",
)

lead = autotouch.Lead(
    "jane-doe",
    email="jane@acme.com",
    first_name="Jane",
    last_name="Doe",
    title="VP of Sales",
    company_name=company.name,
)

pulumi.export("lead_id", lead.lead_id)
```

{{% /choosable %}}
{{% choosable language go %}}

```go
package main

import (
	autotouch "github.com/Autotouch-AI/pulumi-autotouch/sdk/go/autotouch"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		company, err := autotouch.NewCompany(ctx, "acme", &autotouch.CompanyArgs{
			Name:     pulumi.String("Acme Corp"),
			Domain:   pulumi.String("acme.com"),
			Industry: pulumi.String("Software"),
		})
		if err != nil {
			return err
		}

		lead, err := autotouch.NewLead(ctx, "jane-doe", &autotouch.LeadArgs{
			Email:       pulumi.String("jane@acme.com"),
			FirstName:   pulumi.String("Jane"),
			LastName:    pulumi.String("Doe"),
			Title:       pulumi.String("VP of Sales"),
			CompanyName: company.Name,
		})
		if err != nil {
			return err
		}

		ctx.Export("leadId", lead.LeadId)
		return nil
	})
}
```

{{% /choosable %}}
{{% choosable language yaml %}}

```yaml
name: autotouch-example
runtime: yaml
resources:
  acme:
    type: autotouch:index:Company
    properties:
      name: Acme Corp
      domain: acme.com
      industry: Software
  janeDoe:
    type: autotouch:index:Lead
    properties:
      email: jane@acme.com
      firstName: Jane
      lastName: Doe
      title: VP of Sales
      companyName: ${acme.name}
outputs:
  leadId: ${janeDoe.leadId}
```

{{% /choosable %}}
{{< /chooser >}}
