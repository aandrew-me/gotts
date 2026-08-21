package tts

import (
	"os"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

var (
	speakerInitOnce   sync.Once
	speakerSampleRate beep.SampleRate = 44100
)

func initSpeaker(sampleRate beep.SampleRate) error {
	var initErr error
	speakerInitOnce.Do(func() {
		speakerSampleRate = sampleRate
		initErr = speaker.Init(speakerSampleRate, speakerSampleRate.N(time.Second/10))
	})
	return initErr
}

func playAudio(filepath string, syncWait bool) error {
	f, err := os.Open(filepath)
	if err != nil {
		return err
	}

	streamer, format, err := mp3.Decode(f)
	if err != nil {
		f.Close()
		return err
	}

	if err := initSpeaker(format.SampleRate); err != nil {
		streamer.Close()
		f.Close()
		return err
	}

	var resampled beep.Streamer = streamer
	if format.SampleRate != speakerSampleRate {
		resampled = beep.Resample(4, format.SampleRate, speakerSampleRate, streamer)
	}

	done := make(chan struct{})
	speaker.Play(beep.Seq(resampled, beep.Callback(func() {
		close(done)
	})))

	cleanup := func() {
		<-done
		streamer.Close()
		f.Close()
	}

	if syncWait {
		cleanup()
	} else {
		go cleanup()
	}

	return nil
}

// PlayAudio starts playing the audio file asynchronously in the background.
func PlayAudio(filepath string) error {
	return playAudio(filepath, false)
}

// PlayAudioSync plays the audio file and blocks until playback finishes.
func PlayAudioSync(filepath string) error {
	return playAudio(filepath, true)
}
