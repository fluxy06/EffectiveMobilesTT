package models

type UUID string // uuid type

// Subscription представление подписки
type Subscription struct {
	UserId                UUID    `json:"subscriptionId"`
	SubscriptionName      string  `json:"subscriptionName"`
	SubscriptionPrice     float32 `json:"subscriptionPrice"`
	SubscriptionDataBegin string  `json:"subscriptionDataBegin"`
	SubscriptionDataEnd   string  `json:"subscriptionDataEnd"`
}
