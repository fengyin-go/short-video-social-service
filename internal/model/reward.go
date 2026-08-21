package model

import "fmt"

type RewardError struct {
	Temporary bool
	Message   string
}

func (e *RewardError) Error() string { return e.Message }

func BusinessRewardError(message string) error {
	return &RewardError{Message: message}
}

func TemporaryRewardError(message string) error {
	return &RewardError{Temporary: true, Message: message}
}

func RewardShouldRetry(err error) bool {
	return err != nil
}

func RewardErrorText(err error) string {
	return fmt.Sprintf("reward delivery failed: %v", err)
}
