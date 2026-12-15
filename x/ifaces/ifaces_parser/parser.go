package ifaces_parser

import "github.com/gongt/go/x/ifaces"

func GetStringParser(iface any) func(string) error {
	if val, ok := iface.(ifaces.StringParser); ok {
		return func(s string) error {
			val.FromString(s)
			return nil
		}
	} else if val, ok := iface.(ifaces.StringParserE); ok {
		return val.FromString
	}
	return nil
}
