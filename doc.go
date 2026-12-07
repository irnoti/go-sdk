// Package irnoti is the Go SDK for the irnoti platform API: SMS, OTP verification, email, push, voice/VoIP,
// text-to-speech, AI, phonebook and more, on one client.
//
//	c := irnoti.New(os.Getenv("IRNOTI_API_KEY"))
//	res, err := c.Sms.Send(ctx, &irnoti.SmsSendParams{To: "09121234567", Text: "Hi"})
//
// Every call takes a context, optional params struct and returns the decoded JSON (any), a string for text
// answers (CSV) or []byte for binary answers (audio, video). Failures are *APIError.
package irnoti
