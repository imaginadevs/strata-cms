package features

import collectiondomain "github.com/imaginacolombia/cms/internal/core/domain/collection"

// appointmentsCollections defines the Appointments (booking) plugin blueprint —
// aimed at service businesses like beauty/hair salons and dental or medical
// clinics: a catalog of services, the staff who perform them (and which services
// each offers), weekly availability, holidays/time-off, self-booking customers
// (an auth collection, so clients can register and book online or via the API),
// the appointments themselves, and online-payment records against them.
//
// The data model here is provisioned by Install; the booking engine (free-slot
// computation, double-booking prevention, payment-gateway calls) is application
// logic layered on top of these collections.
func appointmentsCollections() []Blueprint {
	money := func(name, label string, required bool) FieldBlueprint {
		return FieldBlueprint{Name: name, DisplayName: label, Type: collectiondomain.FieldTypeDecimal, DBType: "numeric(12,2)", Required: required, DefaultValue: 0}
	}
	return []Blueprint{
		{
			Name: "appointments_services", DisplayName: "Services", Icon: "scissors", Color: "#ec4899",
			Fields: []FieldBlueprint{
				{Name: "name", DisplayName: "Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)", Required: true},
				{Name: "description", DisplayName: "Description", Type: collectiondomain.FieldTypeText, DBType: "text"},
				{Name: "duration_minutes", DisplayName: "Duration (min)", Type: collectiondomain.FieldTypeInteger, DBType: "integer", Required: true, DefaultValue: 30},
				{Name: "buffer_minutes", DisplayName: "Buffer After (min)", Type: collectiondomain.FieldTypeInteger, DBType: "integer", Required: true, DefaultValue: 0},
				money("price", "Price", true),
				currencyField(),
				money("deposit_amount", "Online Deposit", false),
				{Name: "color", DisplayName: "Color", Type: collectiondomain.FieldTypeString, DBType: "varchar(9)"},
				{Name: "active", DisplayName: "Active", Type: collectiondomain.FieldTypeBoolean, DBType: "boolean", Required: true, DefaultValue: true},
			},
		},
		{
			Name: "appointments_staff", DisplayName: "Staff", Icon: "user-round", Color: "#8b5cf6",
			Fields: []FieldBlueprint{
				{Name: "name", DisplayName: "Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)", Required: true},
				{Name: "email", DisplayName: "Email", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)"},
				{Name: "phone", DisplayName: "Phone", Type: collectiondomain.FieldTypeString, DBType: "varchar(50)"},
				{Name: "bio", DisplayName: "Bio", Type: collectiondomain.FieldTypeText, DBType: "text"},
				{Name: "avatar", DisplayName: "Photo", Type: collectiondomain.FieldTypeFile, DBType: "text"},
				{Name: "color", DisplayName: "Color", Type: collectiondomain.FieldTypeString, DBType: "varchar(9)"},
				{Name: "active", DisplayName: "Active", Type: collectiondomain.FieldTypeBoolean, DBType: "boolean", Required: true, DefaultValue: true},
			},
		},
		{
			// Which services each staff member performs (many-to-many junction).
			Name: "appointments_staff_services", DisplayName: "Staff Services", Icon: "link", Color: "#a855f7", Hidden: true,
			CompositeUnique: [][]string{{"staff_id", "service_id"}},
			Fields: []FieldBlueprint{
				{Name: "staff_id", DisplayName: "Staff", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
				{Name: "service_id", DisplayName: "Service", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
			},
		},
		{
			// Weekly recurring availability per staff member. Times are "HH:MM".
			Name: "appointments_schedules", DisplayName: "Availability", Icon: "calendar-clock", Color: "#0ea5e9",
			Fields: []FieldBlueprint{
				{Name: "staff_id", DisplayName: "Staff", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
				choiceField("weekday", "Weekday", "monday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"),
				{Name: "start_time", DisplayName: "Start Time", Type: collectiondomain.FieldTypeTime, DBType: "time", Required: true},
				{Name: "end_time", DisplayName: "End Time", Type: collectiondomain.FieldTypeTime, DBType: "time", Required: true},
				{Name: "active", DisplayName: "Active", Type: collectiondomain.FieldTypeBoolean, DBType: "boolean", Required: true, DefaultValue: true},
			},
		},
		{
			// Holidays and staff time-off. A null staff_id applies business-wide;
			// a range (start_date..end_date) covers vacations and closures.
			Name: "appointments_holidays", DisplayName: "Holidays & Time Off", Icon: "calendar-x", Color: "#ef4444",
			Fields: []FieldBlueprint{
				{Name: "name", DisplayName: "Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)", Required: true},
				{Name: "start_date", DisplayName: "Start Date", Type: collectiondomain.FieldTypeDate, DBType: "date", Required: true},
				{Name: "end_date", DisplayName: "End Date", Type: collectiondomain.FieldTypeDate, DBType: "date"},
				{Name: "staff_id", DisplayName: "Staff (blank = all)", Type: collectiondomain.FieldTypeUUID, DBType: "uuid"},
				{Name: "all_day", DisplayName: "All Day", Type: collectiondomain.FieldTypeBoolean, DBType: "boolean", Required: true, DefaultValue: true},
				{Name: "recurring_yearly", DisplayName: "Repeats Yearly", Type: collectiondomain.FieldTypeBoolean, DBType: "boolean", Required: true, DefaultValue: false},
				{Name: "note", DisplayName: "Note", Type: collectiondomain.FieldTypeText, DBType: "text"},
			},
		},
		{
			// Self-booking clients — an auth collection so they register/sign in
			// (online or via API) separately from back-office cms_users.
			Name: "appointments_customers", DisplayName: "Clients", Icon: "contact-round", Color: "#14b8a6", Type: collectiondomain.CollectionTypeAuth,
			Fields: []FieldBlueprint{
				{Name: "email", DisplayName: "Email", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)", Required: true, Unique: true},
				{Name: "first_name", DisplayName: "First Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(100)"},
				{Name: "last_name", DisplayName: "Last Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(100)"},
				{Name: "phone", DisplayName: "Phone", Type: collectiondomain.FieldTypeString, DBType: "varchar(50)"},
				{Name: "notes", DisplayName: "Notes", Type: collectiondomain.FieldTypeText, DBType: "text"},
			},
		},
		{
			Name: "appointments_appointments", DisplayName: "Appointments", Icon: "calendar-check", Color: "#f59e0b",
			Fields: []FieldBlueprint{
				{Name: "service_id", DisplayName: "Service", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
				{Name: "staff_id", DisplayName: "Staff", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
				{Name: "customer_id", DisplayName: "Client", Type: collectiondomain.FieldTypeUUID, DBType: "uuid"},
				// Denormalized contact snapshot — supports guest/API bookings and
				// is what the confirmation email is sent to.
				{Name: "customer_name", DisplayName: "Client Name", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)"},
				{Name: "customer_email", DisplayName: "Client Email", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)"},
				{Name: "customer_phone", DisplayName: "Client Phone", Type: collectiondomain.FieldTypeString, DBType: "varchar(50)"},
				{Name: "start_at", DisplayName: "Start", Type: collectiondomain.FieldTypeDateTime, DBType: "timestamptz", Required: true},
				{Name: "end_at", DisplayName: "End", Type: collectiondomain.FieldTypeDateTime, DBType: "timestamptz", Required: true},
				statusField("pending", "pending", "confirmed", "completed", "cancelled", "no_show"),
				choiceField("payment_status", "Payment Status", "unpaid", "unpaid", "deposit_paid", "paid", "refunded"),
				choiceField("source", "Source", "admin", "admin", "online", "api"),
				money("price", "Price", false),
				currencyField(),
				{Name: "notes", DisplayName: "Notes", Type: collectiondomain.FieldTypeText, DBType: "text"},
			},
		},
		{
			// Online-payment records against an appointment (deposit or full).
			Name: "appointments_payments", DisplayName: "Payments", Icon: "credit-card", Color: "#22c55e", Hidden: true,
			Fields: []FieldBlueprint{
				{Name: "appointment_id", DisplayName: "Appointment", Type: collectiondomain.FieldTypeUUID, DBType: "uuid", Required: true},
				money("amount", "Amount", true),
				currencyField(),
				choiceField("provider", "Provider", "manual", "manual", "stripe", "mercadopago", "paypal", "wompi"),
				statusField("pending", "pending", "succeeded", "failed", "refunded"),
				{Name: "provider_ref", DisplayName: "Provider Reference", Type: collectiondomain.FieldTypeString, DBType: "varchar(255)"},
				{Name: "method", DisplayName: "Method", Type: collectiondomain.FieldTypeString, DBType: "varchar(100)"},
				{Name: "paid_at", DisplayName: "Paid At", Type: collectiondomain.FieldTypeDateTime, DBType: "timestamptz"},
			},
		},
	}
}

func appointmentsRelations() []RelationSpec {
	m2o := collectiondomain.RelationManyToOne
	return []RelationSpec{
		{CollectionMany: "appointments_staff_services", FieldMany: "staff_id", CollectionOne: "appointments_staff", Type: m2o, OnDelete: "cascade"},
		{CollectionMany: "appointments_staff_services", FieldMany: "service_id", CollectionOne: "appointments_services", Type: m2o, OnDelete: "cascade"},
		{CollectionMany: "appointments_schedules", FieldMany: "staff_id", CollectionOne: "appointments_staff", Type: m2o, OnDelete: "cascade"},
		{CollectionMany: "appointments_holidays", FieldMany: "staff_id", CollectionOne: "appointments_staff", Type: m2o, OnDelete: "set_null"},
		{CollectionMany: "appointments_appointments", FieldMany: "service_id", CollectionOne: "appointments_services", Type: m2o, OnDelete: "restrict"},
		{CollectionMany: "appointments_appointments", FieldMany: "staff_id", CollectionOne: "appointments_staff", Type: m2o, OnDelete: "restrict"},
		{CollectionMany: "appointments_appointments", FieldMany: "customer_id", CollectionOne: "appointments_customers", Type: m2o, OnDelete: "set_null"},
		{CollectionMany: "appointments_payments", FieldMany: "appointment_id", CollectionOne: "appointments_appointments", Type: m2o, OnDelete: "cascade"},
	}
}
