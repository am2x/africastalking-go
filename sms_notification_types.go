package africastalking

// DeliveryStatus value that stores status of message delivery.
type DeliveryStatus string

const (
	// Sent message has successfully been sent by our network.
	Sent DeliveryStatus = "sent"
	// Submitted message has successfully been submitted to the MSP (Mobile Service Provider).
	Submitted DeliveryStatus = "submitted"
	// Buffered message has been queued by the MSP.
	Buffered DeliveryStatus = "buffered"
	// Rejected message has been rejected by the MSP. This is a final status.
	Rejected DeliveryStatus = "rejected"
	// Success message has successfully been delivered to the receiver’s handset. This is a final status.
	Success DeliveryStatus = "success"
	// Failed message could not be delivered to the receiver’s handset. This is a final status.
	Failed DeliveryStatus = "failed"
	// AbsentSubscriber message was not delivered since user’s SIM card was not reachable on the network either phone was off or in a place with no network coverage.
	AbsentSubscriber DeliveryStatus = "absentSubscriber"
	// Expired message was discarded by the telco as it was flagged, either some content in the message or the sender ID use was flagged on their firewall.
	Expired DeliveryStatus = "expired"
)

// FailureReason value for message failure cause.
type FailureReason string

const (
	// InsufficientCredit occurs when the subscriber doesn’t have enough airtime for a premium subscription service/message.
	InsufficientCredit FailureReason = "InsufficientCredit"
	// InvalidLinkID occurs when a message is sent with an invalid linkId for an onDemand service.
	InvalidLinkID FailureReason = "InvalidLinkId"
	// UserIsInactive occurs when the subscriber is inactive or the account deactivated by the MSP (Mobile Service Provider).
	UserIsInactive FailureReason = "UserIsInactive"
	// UserInBlackList occurs if the user has been blacklisted not to receive messages from a particular service (shortcode or keyword).
	UserInBlackList FailureReason = "UserInBlackList"
	// UserAccountSuspended occurs when the mobile subscriber has been suspended by the MSP.
	UserAccountSuspended FailureReason = "UserAccountSuspended"
	// NotNetworkSubscriber occurs when the message is passed to an MSP where the subscriber doesn’t belong.
	NotNetworkSubscriber FailureReason = "NotNetworkSubscriber"
	// UserNotSubscribedToProduct occurs when the message from a subscription product is sent to a phone number that has not subscribed to the product.
	UserNotSubscribedToProduct FailureReason = "UserNotSubscribedToProduct"
	// UserDoesNotExist occurs when the message is sent to a non-existent mobile number.
	UserDoesNotExist FailureReason = "UserDoesNotExist"
	// DeliveryFailure occurs when message delivery fails for any reason not listed above or where the MSP didn’t provide a delivery failure reason.
	DeliveryFailure FailureReason = "DeliveryFailure"
	// DoNotDisturbRejection only applies to Nigeria. When attempting to send an SMS message with a promotional sender ID
	// outside the allowed time window(8pm-8am), the API will return an HTTP 409 status code,
	// indicating a conflict. This error code signifies that the request conflicts with the predefined time
	// restrictions for promotional sender IDs by the NCC.
	DoNotDisturbRejection FailureReason = "DoNotDisturbRejection"
)

// TelcoCode is a unique code used to identify the telco that handled the message
type TelcoCode int

// DeliveryReport payload used to receive delivery reports.
type DeliveryReport struct {
	// Id is an identifier for each message. This is the same id as the one in the response when a message is sent.
	ID string `json:"id"`
	// Status of the message.
	Status DeliveryStatus `json:"status"`
	// PhoneNumber that the message was sent out to.
	PhoneNumber string `json:"phoneNumber"`
	// NetworkCode is the telco's unique code.
	NetworkCode TelcoCode `json:"networkCode"`
	// FailureReason provided if status is Rejected or Failed.
	FailureReason FailureReason `json:"failureReason"`
	// RetryCount is the number of times the request to send a message to the device was retried before it succeeded or definitely failed.
	RetryCount int `json:"retryCount"`
}

// BulkSmsOptOut is the payload sent when a user opts receiving messages from your SenderID.
type BulkSmsOptOut struct {
	// SenderID is the shortcode/alphanumeric sender id the user opted out from.
	SenderID string `json:"senderId"`
	// PhoneNumber will contain the phone number of the subscriber who opted out.
	PhoneNumber string `json:"phoneNumber"`
}

// IncomingMessage is the payload received from incoming messages.
type IncomingMessage struct {
	// Date and time when the message was received.
	Date string `json:"date"`
	// From number that sent the message.
	From string `json:"from"`
	// ID used to store this message.
	ID string `json:"id"`
	// LinkID required when responding to an on-demand user request with a premium message.
	LinkID string `json:"linkId"`
	// Text message content.
	Text string `json:"text"`
	// To is the number to which the message was sent.
	To string `json:"to"`
	// Cost incurred to send this sms.
	Cost string `json:"cost"`
	// NetworkCode is a unique identifier for the telco that handled the message.
	NetworkCode TelcoCode `json:"networkCode"`
}

// SubscriptionNotification is payload you receive premium sms subscription notifications.
type SubscriptionNotification struct {
	// PhoneNumber to subscribe or unsubscribe.
	PhoneNumber string `json:"phoneNumber"`
	// ShortCode that has this product.
	ShortCode string `json:"shortCode"`
	// Keyword of the product that the user has subscribed or unsubscribed from.
	Keyword string `json:"keyword"`
	// UpdateType type of the update. The value could either be addition or deletion.
	UpdateType string `json:"updateType"`
}
