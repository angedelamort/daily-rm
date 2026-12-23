package api

import (
	"net"
	"testing"
	"time"
)

func TestHomeFailsFastWhenServerDown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()

	c := New("http://"+addr, "tok")
	start := time.Now()
	_, err = c.Home("top", 0)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected connection error")
	}
	if elapsed > 6*time.Second {
		t.Fatalf("server-down lookup took %s", elapsed)
	}
}
