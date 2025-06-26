package sequencer

import (
	"fmt"
	"log"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
)

type PlaybackParams struct {
	Seq Sequencer
	Bpm int
	Swing float32
	SampleRate beep.SampleRate
}

func Playback(params *PlaybackParams, seq *Sequencer) error {
	
	err := speaker.Init(params.SampleRate, params.SampleRate.N(time.Second / 20))
	if err != nil {
		log.Fatalln("Unable to start playback: ", err)
		return err
	}

	beatDuration := time.Second * 60 / time.Duration(params.Bpm * 4)
	swing := time.Millisecond * time.Duration((float32(beatDuration.Milliseconds()) * params.Swing / 2))
	ticker := time.NewTicker(beatDuration) 
	defer ticker.Stop()
	fmt.Printf("Playing at %d bpm...\n", params.Bpm)
	for range ticker.C {
		if seq.CurrentStep % 2  == 1 {
			time.Sleep(swing)
		}
		speaker.Play(seq.GetStepSamples(seq.CurrentStep))
		seq.UpdateStep()
	}

	return nil
}
