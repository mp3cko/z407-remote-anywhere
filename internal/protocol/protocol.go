// Package protocol holds the Logitech Z407 BLE protocol constants.
// Based on https://github.com/freundTech/logi-z407-reverse-engineering
package protocol

const (
	ServiceUUID  = "0000fdc2-0000-1000-8000-00805f9b34fb"
	CommandUUID  = "c2e758b9-0e78-41e0-b0cb-98a593193fc5"
	ResponseUUID = "b84ac9c6-29c5-46d4-bba1-9d534784330f"
)

// Command is a raw GATT command payload.
type Command []byte

var (
	Handshake      = Command{0x84, 0x05} // first step of the handshake
	HandshakeAck   = Command{0x84, 0x00} // second step, answers NotifyHandshake
	BassUp         = Command{0x80, 0x00}
	BassDown       = Command{0x80, 0x01}
	VolumeUp       = Command{0x80, 0x02}
	VolumeDown     = Command{0x80, 0x03}
	PlayPause      = Command{0x80, 0x04}
	NextTrack      = Command{0x80, 0x05}
	PrevTrack      = Command{0x80, 0x06}
	InputBluetooth = Command{0x81, 0x01}
	InputAux       = Command{0x81, 0x02}
	InputUSB       = Command{0x81, 0x03}
	BluetoothPair  = Command{0x82, 0x00}
	FactoryReset   = Command{0x83, 0x00}
)

// NotifyHandshake is the speaker's answer to Handshake, sent on ResponseUUID
// like all its notifications. Without a HandshakeAck it soon disconnects.
var NotifyHandshake = []byte{0xd4, 0x05, 0x01}

// The inputs of the speakers, as the HTTP API names them.
const (
	Bluetooth = "bluetooth"
	Aux       = "aux"
	USB       = "usb"
)

// ReadyInput reports whether data is the notification that ends the
// handshake (d4 00 xx), and the active input it names.
func ReadyInput(data []byte) (input string, ok bool) {
	if len(data) != 3 || data[0] != 0xd4 || data[1] != 0x00 {
		return "", false
	}
	switch data[2] {
	case 0x01:
		return Bluetooth, true
	case 0x02:
		return Aux, true
	case 0x03:
		return USB, true
	}
	return "", false
}

// ChangedInput reports whether data is the notification that the speakers
// have switched to another input (cf xx), and which one.
func ChangedInput(data []byte) (input string, ok bool) {
	if len(data) != 2 || data[0] != 0xcf {
		return "", false
	}
	switch data[1] {
	case 0x04:
		return Bluetooth, true
	case 0x05:
		return Aux, true
	case 0x06:
		return USB, true
	}
	return "", false
}
