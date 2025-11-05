package connection

import (
	"log"
	"os"
	"golang.org/x/sys/unix"
)


func OpenSerialPort(port string) (*os.File, error) {
	serialPort, err := os.OpenFile(port, os.O_RDWR|os.O_CREATE|unix.O_NOCTTY, 0666)
	if err != nil {
		log.Fatalf("Failed to open serial port: %v", err)
		return nil, err
	}
	return serialPort, nil
}

func CloseSerialPort(serialPort *os.File) error {
	return serialPort.Close()
}