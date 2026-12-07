package irnoti_test

import (
	"context"
	"errors"
	"fmt"

	irnoti "github.com/irnoti/go-sdk"
)

func ExampleClient_sendSMS() {
	c := irnoti.New("irn_test_xxxxxxxx")
	_, err := c.SMS.Send(context.Background(), &irnoti.SMSSendParams{To: "09121234567", Text: "Hi", IdempotencyKey: "order-42"})
	var apiErr *irnoti.APIError
	if errors.As(err, &apiErr) && apiErr.IsInsufficientBalance() {
		fmt.Println("top up")
	}
}
