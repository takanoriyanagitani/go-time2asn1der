package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"time"

	t2d "github.com/takanoriyanagitani/go-time2asn1der"
)

var ErrInvalidMethod error = errors.New("unknown method")

func time2der(input time.Time, method string) ([]byte, error) {
	switch method {
	case "generalized":
		return t2d.TimeToDerGen(input)
	case "utc":
		return t2d.TimeToDerUtc(input)
	default:
		return nil, ErrInvalidMethod
	}
}

func sub(input time.Time, method string) error {
	der, err := time2der(input, method)
	if nil != err {
		return err
	}

	_, err = os.Stdout.Write(der)
	return err
}

func parseTime(timeStr string) (time.Time, error) {
	if "" == timeStr {
		return time.Now(), nil
	}
	return time.Parse(time.RFC3339, timeStr)
}

func run() error {
	var method string
	var timeStr string
	flag.StringVar(&method, "method", "generalized", "time type: generalized | utc")
	flag.StringVar(&timeStr, "time", "", "time in RFC3339 format. now if empty.")
	flag.Parse()

	t, err := parseTime(timeStr)
	if nil != err {
		return err
	}

	return sub(t, method)
}

func main() {
	err := run()
	if nil != err {
		log.Printf("%v\n", err)
	}
}
