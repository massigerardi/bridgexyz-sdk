package webhooks

// pathWebhooks is the base path of every webhook endpoint route.
const pathWebhooks = "/webhooks"

// pathWebhookEvents is the path of the account-wide webhook events list.
const pathWebhookEvents = "/webhook_events"

// Path segments of the routes under one webhook endpoint.
const (
	// segmentEvents is the upcoming events segment of
	// /webhooks/{webhookID}/events.
	segmentEvents = "events"
	// segmentLogs is the delivery logs segment of /webhooks/{webhookID}/logs.
	segmentLogs = "logs"
	// segmentSend is the event redelivery segment of
	// /webhooks/{webhookID}/send.
	segmentSend = "send"
)
