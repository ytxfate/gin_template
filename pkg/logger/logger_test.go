package logger

import (
	"testing"
)

func TestLogger(t *testing.T) {
	initLogger(false)
	Debug("Debug")
	Info("Info")
	Warn("Warn")
	Error("Error")
	DPanic("DPanic")

	Debugf("Debugf: %s", "Debugf")
	Infof("Infof: %s", "Infof")
	Warnf("Warnf: %s", "Warnf")
	Errorf("Errorf: %s", "Errorf")
	DPanicf("DPanicf: %s", "DPanicf")
}

func TestLogger2(t *testing.T) {
	initLogger(true)
	Debug("Debug")
	Info("Info")
	Warn("Warn")
	Error("Error")
	DPanic("DPanic")

	Debugf("Debugf: %s", "Debugf")
	Infof("Infof: %s", "Infof")
	Warnf("Warnf: %s", "Warnf")
	Errorf("Errorf: %s", "Errorf")
	DPanicf("DPanicf: %s", "DPanicf")
}

func TestLogger3(t *testing.T) {
	defer func() {
		err := recover()
		if err == nil {
			t.Fatal("panic")
		}
	}()
	initLogger(true)
	Panic("Panic")
}

func TestLogger4(t *testing.T) {
	defer func() {
		err := recover()
		if err == nil {
			t.Fatal("Panicf")
		}
	}()
	initLogger(true)
	Panicf("Panicf: %s", "Panicf")
}

func TestLogger5(t *testing.T) {
	initLogger(true)
	initLogger(true)
	Info("Info")
}

func TestLogger6(t *testing.T) {
	initLogger(false)
	NDebug("TT", "Debug")
	NInfo("TT", "Info")
	NWarn("TT", "Warn")
	NError("TT", "Error")
	NDPanic("TT", "DPanic")

	NDebugf("TT", "Debugf: %s", "Debugf")
	NInfof("TT", "Infof: %s", "Infof")
	NWarnf("TT", "Warnf: %s", "Warnf")
	NErrorf("TT", "Errorf: %s", "Errorf")
	NDPanicf("TT", "DPanicf: %s", "DPanicf")
}
