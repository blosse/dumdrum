package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/blosse/dumdrum/sequencer"
	"github.com/blosse/dumdrum/samples"
	"github.com/gopxl/beep/speaker"
)

var bpmFlag = flag.Int("bpm", 120, "Set BPM")
var patternFlag = flag.String("pattern", "basic_rock", "Select drum pattern")

func main() {
	// Make oompa-oompa noises here
	flag.Parse()
	sampleMap, err := samples.LoadSamplePack("samples/CR78")
	if err != nil {
		log.Fatal("Unable to load samples", err)
	}
	pattern, err := sequencer.LoadPatternFromFile("patterns/" + *patternFlag + ".json")
	if err != nil {
		log.Fatal(err)
	}
	seq := sequencer.InitSequenceFromPattern(pattern, sampleMap)

	sampleRate := sampleMap["Kick"].Buffer.Format().SampleRate
	speaker.Init(sampleRate, sampleRate.N(time.Second / 20))

	bpm := *bpmFlag
	ticker := time.NewTicker(time.Second * 60 / time.Duration(bpm * 4)) // Two steps per beat
	defer ticker.Stop()
	fmt.Printf("Playing at %d bpm...\n", bpm)
	for range ticker.C {
		speaker.Play(seq.GetStepSamples(seq.CurrentStep))
		// Increment current seq step here
		seq.UpdateStep()
	}
}
