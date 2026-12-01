package features

import "github.com/imaginacolombia/cms/internal/core/email"

// Plugin-owned email template keys. Templates are code-owned defaults shared by
// every tenant; branding is injected at render time, and a tenant may override.
const (
	EmailKeyBlogEntryCreated        = "blog.entry.created"
	EmailKeyAppointmentCreated      = "appointment.created"
	EmailKeyAppointmentConfirmation = "appointment.confirmation"
)

// RegisterEmailTemplates registers every plugin's default email templates into
// the shared registry. Called once at startup from the server wiring.
func RegisterEmailTemplates(r *email.Registry) {
	r.Register(EmailKeyBlogEntryCreated, email.Template{
		Subject: `New blog post{{with index .Data.item "title"}}: {{.}}{{end}}`,
		HTML: `<h2 style="margin:0 0 12px;font-size:20px;">New blog post created</h2>
<p>A new post was just created in <strong>{{.Brand.TenantName}}</strong>.</p>
<table role="presentation" cellpadding="0" cellspacing="0" style="margin:16px 0;font-size:14px;">
{{with index .Data.item "title"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Title</td><td style="padding:4px 0;font-weight:bold;">{{.}}</td></tr>{{end}}
{{with index .Data.item "slug"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Slug</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
{{with index .Data.item "status"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Status</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
</table>
<p style="color:#6b7280;font-size:13px;">Open the admin to review and publish it.</p>`,
		Text: `New blog post created in {{.Brand.TenantName}}.
{{with index .Data.item "title"}}Title: {{.}}
{{end}}{{with index .Data.item "slug"}}Slug: {{.}}
{{end}}Open the admin to review and publish it.`,
	})

	// Appointments — admin notification when a booking is created.
	r.Register(EmailKeyAppointmentCreated, email.Template{
		Subject: `New appointment{{with index .Data.item "customer_name"}} · {{.}}{{end}}`,
		HTML: `<h2 style="margin:0 0 12px;font-size:20px;">New appointment booked</h2>
<p>A new appointment was created in <strong>{{.Brand.TenantName}}</strong>.</p>
<table role="presentation" cellpadding="0" cellspacing="0" style="margin:16px 0;font-size:14px;">
{{with index .Data.item "customer_name"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Client</td><td style="padding:4px 0;font-weight:bold;">{{.}}</td></tr>{{end}}
{{with index .Data.item "customer_email"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Email</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
{{with index .Data.item "customer_phone"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Phone</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
{{with index .Data.item "start_at"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Starts</td><td style="padding:4px 0;font-weight:bold;">{{.}}</td></tr>{{end}}
{{with index .Data.item "status"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Status</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
</table>
<p style="color:#6b7280;font-size:13px;">Open the admin to manage this appointment.</p>`,
		Text: `New appointment booked in {{.Brand.TenantName}}.
{{with index .Data.item "customer_name"}}Client: {{.}}
{{end}}{{with index .Data.item "customer_email"}}Email: {{.}}
{{end}}{{with index .Data.item "start_at"}}Starts: {{.}}
{{end}}{{with index .Data.item "status"}}Status: {{.}}
{{end}}Open the admin to manage this appointment.`,
	})

	// Appointments — confirmation sent to the client's email.
	r.Register(EmailKeyAppointmentConfirmation, email.Template{
		Subject: `Your appointment at {{.Brand.TenantName}} is booked`,
		HTML: `<h2 style="margin:0 0 12px;font-size:20px;">Your appointment is booked{{with index .Data.item "customer_name"}}, {{.}}{{end}}</h2>
<p>Thank you for booking with <strong>{{.Brand.TenantName}}</strong>. Here are your details:</p>
<table role="presentation" cellpadding="0" cellspacing="0" style="margin:16px 0;font-size:14px;">
{{with index .Data.item "start_at"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">When</td><td style="padding:4px 0;font-weight:bold;">{{.}}</td></tr>{{end}}
{{with index .Data.item "status"}}<tr><td style="padding:4px 12px 4px 0;color:#6b7280;">Status</td><td style="padding:4px 0;">{{.}}</td></tr>{{end}}
</table>
<p style="color:#6b7280;font-size:13px;">Need to change it? Just reply to this email or contact us.</p>`,
		Text: `Your appointment is booked{{with index .Data.item "customer_name"}}, {{.}}{{end}}.
Thank you for booking with {{.Brand.TenantName}}.
{{with index .Data.item "start_at"}}When: {{.}}
{{end}}{{with index .Data.item "status"}}Status: {{.}}
{{end}}Need to change it? Just reply to this email or contact us.`,
	})
}
