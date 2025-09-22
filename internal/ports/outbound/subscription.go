package outbound

type SubscriptionRepository interface {
	Save(url string) error
	GetAll() ([]string, error)
}
