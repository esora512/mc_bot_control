package retromc

import (
	"errors"
	"net"
	"time"
)

type botConn struct{}
type botAddr struct{}

func (botAddr) Network() string { return "bot" }
func (botAddr) String() string  { return "bot:0" }

func (botConn) Read([]byte) (int, error)         { return 0, errors.New("bots don't send packets") }
func (botConn) Write(p []byte) (int, error)      { return len(p), nil }
func (botConn) Close() error                     { return nil }
func (botConn) LocalAddr() net.Addr              { return botAddr{} }
func (botConn) RemoteAddr() net.Addr             { return botAddr{} }
func (botConn) SetDeadline(time.Time) error      { return nil }
func (botConn) SetReadDeadline(time.Time) error  { return nil }
func (botConn) SetWriteDeadline(time.Time) error { return nil }
