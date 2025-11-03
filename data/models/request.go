package models

type SubscriptionRequest struct {
	SubscriptionName      string  `json:"subscriptionName"`
	SubscriptionPrice     float32 `json:"subscriptionPrice"`
	UserId                UUID    `json:"userId"`
	SubscriptionDateStart string  `json:"subscriptionDate"`
}
