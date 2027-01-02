package backend

import (
	"errors"
	"os"
	"reflect"
	"runtime"
	"testing"
)

type fakeRecordingProcess struct {
	startErr    error
	signalErr   error
	waitErr     error
	startCalls  int
	signalCalls []os.Signal
	waitCalls   int
}

func (p *fakeRecordingProcess) Start() error {
	p.startCalls++
	return p.startErr
}

func (p *fakeRecordingProcess) Signal(signal os.Signal) error {
	p.signalCalls = append(p.signalCalls, signal)
	return p.signalErr
}

func (p *fakeRecordingProcess) Wait() error {
	p.waitCalls++
	return p.waitErr
}

func TestScreenRecord_Start(t *testing.T) {
	process := &fakeRecordingProcess{}
	var commandName string
	var commandArgs []string
	factoryCalls := 0
	screenRecord := &ScreenRecord{
		commandFactory: func(name string, args ...string) recordingProcess {
			factoryCalls++
			commandName = name
			commandArgs = args
			return process
		},
	}

	if err := screenRecord.Start(); err != nil {
		t.Fatalf("Start() returned an error: %v", err)
	}
	if !screenRecord.active {
		t.Error("Start() did not set active to true")
	}
	if process.startCalls != 1 {
		t.Errorf("command Start() called %d times, want 1", process.startCalls)
	}
	if commandName == "" {
		t.Error("command name was empty")
	}

	format, input := getFFmpegInputArgs(runtime.GOOS)
	wantArgs := []string{"-y", "-f", format, "-i", input, "-r", "30", "-s", "1920x1080", "screen_record.mp4"}
	if !reflect.DeepEqual(commandArgs, wantArgs) {
		t.Errorf("command args = %v, want %v", commandArgs, wantArgs)
	}

	if err := screenRecord.Start(); err == nil {
		t.Error("Start() did not return an error when recording was already active")
	}
	if factoryCalls != 1 {
		t.Errorf("command factory called %d times, want 1", factoryCalls)
	}
}

func TestScreenRecord_StartFailure(t *testing.T) {
	process := &fakeRecordingProcess{startErr: errors.New("start failed")}
	screenRecord := &ScreenRecord{
		commandFactory: func(string, ...string) recordingProcess {
			return process
		},
	}

	if err := screenRecord.Start(); err == nil {
		t.Fatal("Start() returned no error when command Start() failed")
	}
	if screenRecord.active {
		t.Error("Start() set active to true after command Start() failed")
	}
}

func TestScreenRecord_Stop(t *testing.T) {
	process := &fakeRecordingProcess{}
	screenRecord := &ScreenRecord{
		commandFactory: func(string, ...string) recordingProcess {
			return process
		},
	}

	if err := screenRecord.Stop(); err == nil {
		t.Fatal("Stop() did not return an error when no recording was active")
	}
	if err := screenRecord.Start(); err != nil {
		t.Fatalf("Start() returned an error: %v", err)
	}
	if err := screenRecord.Stop(); err != nil {
		t.Fatalf("Stop() returned an error: %v", err)
	}

	if screenRecord.active {
		t.Error("Stop() did not set active to false")
	}
	if process.waitCalls != 1 {
		t.Errorf("command Wait() called %d times, want 1", process.waitCalls)
	}
	if !reflect.DeepEqual(process.signalCalls, []os.Signal{os.Interrupt}) {
		t.Errorf("command signals = %v, want [%v]", process.signalCalls, os.Interrupt)
	}
}

func TestScreenRecord_StopSignalFailure(t *testing.T) {
	process := &fakeRecordingProcess{signalErr: errors.New("signal failed")}
	screenRecord := &ScreenRecord{
		commandFactory: func(string, ...string) recordingProcess {
			return process
		},
	}
	if err := screenRecord.Start(); err != nil {
		t.Fatalf("Start() returned an error: %v", err)
	}

	if err := screenRecord.Stop(); err == nil {
		t.Fatal("Stop() returned no error when signaling the process failed")
	}
	if !screenRecord.active {
		t.Error("Stop() cleared active after signaling the process failed")
	}
	if process.waitCalls != 0 {
		t.Errorf("command Wait() called %d times after signal failure, want 0", process.waitCalls)
	}
}
