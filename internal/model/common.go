package model

import (
	"errors"
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	OK    bool        `json:"ok"`
	Error ErrorDetail `json:"error"`
}

type OKResponse struct {
	OK bool `json:"ok"`
}

type DataResponse struct {
	OK   bool `json:"ok"`
	Data any  `json:"data"`
}

func ValidateDate(value string) error {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	_, err := time.Parse(DateLayout, value)
	if err != nil {
		return errors.New("date must be YYYY-MM-DD")
	}
	return nil
}

func TodayIn(timezone string) string {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.Local
	}
	return time.Now().In(loc).Format(DateLayout)
}
