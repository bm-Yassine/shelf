package main

import (
	"net/http"
	"net/http/cookiejar"
	"strconv"
)

func newCookieJar() (http.CookieJar, error) {
	return cookiejar.New(nil)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
