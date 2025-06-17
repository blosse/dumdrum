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

	pattern, err := sequencer.LoadPatternFromFile("patterns/basic_rock.json")
	if err != nil {
		log.Fatal(err)
	}
	for step, sampleName := range(pattern.Steps) {
		fmt.Printf("Step %d: %s\n", step, sampleName)
	}
	seq := sequencer.InitSequenceFromPattern(pattern, samples)

	// Add kicks
	// seq.Add(1, bKick)
	// seq.Add(5, bKick)
	// seq.Add(8, bKick)

	// // Add snare
	// seq.Add(3, bSnare)
	// seq.Add(7, bSnare)

	// // Add hats
	// seq.Add(2, bHat)
	// seq.Add(4, bHat)
	// seq.Add(6, bHat)
	// seq.Add(8, bHat)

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
