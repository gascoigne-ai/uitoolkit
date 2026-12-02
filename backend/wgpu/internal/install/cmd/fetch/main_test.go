package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunRefusesBadArguments(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no dir", nil, "-dir"},
		{"relative dir", []string{"-dir", "cache"}, "absolute"},
		{"unpinned platform", []string{"-dir", "/tmp/x", "-os", "plan9", "-arch", "amd64"}, "plan9-amd64"},
		{"unknown flag", []string{"-nope"}, "nope"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			err := run(context.Background(), test.args, &output)
			if err == nil || !strings.Contains(err.Error()+output.String(), test.want) {
				t.Errorf("run(%v) = %v, output %q; want an error naming %q", test.args, err, output.String(), test.want)
			}
		})
	}
}
