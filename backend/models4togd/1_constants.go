package models4togd

const SubscriptionsCollection = "subscriptions"

const All = "*"

func IsAll(activities []string) bool {
	return len(activities) == 1 && activities[0] == All
}
