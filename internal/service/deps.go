package service

import (
	"errands-backend/internal/auth"
	"errands-backend/internal/infra"
	"errands-backend/internal/repository"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Services struct {
	User     *UserService
	Address  *AddressService
	Order    *OrderService
	Rider    *RiderService
	Payment  *PaymentService
	Message  *MessageService
	Review   *ReviewService
	System   *SystemService
}

type Deps struct {
	Repos     *repository.Repositories
	Redis     *redis.Client
	JWT       *auth.JWT
	Publisher infra.Publisher
	Logger    *zap.Logger
	Config    Config
}

type Config struct {
	UploadDir             string
	PaymentCallbackSecret string
}

func NewServices(deps Deps) *Services {
	return &Services{
		User:     NewUserService(deps.Repos.User, deps.JWT),
		Address:  NewAddressService(deps.Repos.Address),
		Order:    NewOrderService(deps.Repos.Order, deps.Repos.Rider),
		Rider:    NewRiderService(deps.Repos.Rider),
		Payment:  NewPaymentService(deps.Repos.Payment, deps.Repos.Order, deps.Config),
		Message:  NewMessageService(deps.Repos.Message, deps.Repos.Order, deps.Publisher),
		Review:   NewReviewService(deps.Repos.Review, deps.Repos.Order, deps.Repos.User),
		System:   NewSystemService(deps.Config),
	}
}
