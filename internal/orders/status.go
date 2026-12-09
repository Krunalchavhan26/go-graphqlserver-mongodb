package orders

import (
	"fmt"
	"io"
	"strconv"
)

// Status is an order's status. The values match the GraphQL OrderStatus enum,
// and are stored in MongoDB as-is.
type Status string

const (
	StatusPending   Status = "PENDING"
	StatusShipped   Status = "SHIPPED"
	StatusDelivered Status = "DELIVERED"
	StatusCancelled Status = "CANCELLED"
)

func (s Status) IsValid() bool {
	switch s {
	case StatusPending, StatusShipped, StatusDelivered, StatusCancelled:
		return true
	}
	return false
}

// UnmarshalGQL lets gqlgen read the OrderStatus enum straight into Status.
func (s *Status) UnmarshalGQL(v any) error {
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("OrderStatus must be a string")
	}
	*s = Status(str)
	if !s.IsValid() {
		return fmt.Errorf("%s is not a valid OrderStatus", str)
	}
	return nil
}

// MarshalGQL lets gqlgen write Status as the OrderStatus enum.
func (s Status) MarshalGQL(w io.Writer) {
	fmt.Fprint(w, strconv.Quote(string(s)))
}
