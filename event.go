package africastalking

// EventType is the description of the event (for example, `delivery.report`)
type EventType string

const (
	// SMSBulkOptOut type for bulk sms opt out callback event.
	SMSBulkOptOut EventType = "bulk.sms.opt.out"
	// SMSDeliveryReport type for sms delivery report callback event.
	SMSDeliveryReport EventType = "delivery.report"
	// SMSIncomingMessage type for incoming message callback event.
	SMSIncomingMessage EventType = "incoming.message"
	// SMSSubscriptionNotification type for subscription notification callback event.
	SMSSubscriptionNotification EventType = "subscription.notification"
)

// Event is a type for callback response.
type Event struct {
	Type EventType
	Data any
}
