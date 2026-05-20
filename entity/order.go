package entity
import(
	"time"
)

type Order struct {
    ID        string
    UserID    string
    Items     []OrderItem
    Status    string
    Total     float64
    CreatedAt time.Time
}