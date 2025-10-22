package awsutil

import "context"

// Paginate repeatedly calls the provided function, passing in the current token, until it returns a nil/empty token.
// The fn should return the next token (or nil/empty string to stop) and any error.
func Paginate(ctx context.Context, fn func(token *string) (*string, error)) error {
	var token *string
	for {
		next, err := fn(token)
		if err != nil {
			return err
		}
		if next == nil || *next == "" {
			break
		}
		token = next
	}
	return nil
}
