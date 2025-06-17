package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/blosse/dumdrum/sequencer"
	"github.com/gopxl/beep/speaker"
)

var bpmFlag = flag.Int("bpm", 120, "Set BPM")
var patternFlag = flag.String("pattern", "basic_rock", "Select drum pattern")

func main() {
	// Make oompa-oompa noises here
	flag.Parse()
	samples := make(map[string]*sequencer.DrumSampleBuffer)

	// Load samples and store in map
	bKick, err := sequencer.LoadSample("samples/Kick.wav")
	if err != nil {
		log.Fatal(err)
	}
	samples["kick"] = bKick
	bSnare, err := sequencer.LoadSample("samples/Snare.wav")
	if err != nil {
		log.Fatal(err)
	}
	samples["snare"] = bSnare
	bHat, err := sequencer.LoadSample("samples/HiHat.wav")
	if err != nil {
		log.Fatal(err)
	}
	samples["hat"] = bHat

	pattern, err := sequencer.LoadPatternFromFile("patterns/" + *patternFlag + ".json")
	if err != nil {
		log.Fatal(err)
	}
	seq := sequencer.InitSequenceFromPattern(pattern, samples)

	sampleRate := bKick.Format.SampleRate
	speaker.Init(sampleRate, sampleRate.N(time.Second / 10))

	bpm := *bpmFlag
	ticker := time.NewTicker(time.Second * 60 / time.Duration(bpm * 2)) // Two steps per beat
	defer ticker.Stop()
	fmt.Printf("Playing at %d bpm...\n", bpm)
	for range ticker.C {
		speaker.Play(seq.GetStepSamples(seq.CurrentStep))
		// Increment current seq step here
		seq.UpdateStep()
	}
}
