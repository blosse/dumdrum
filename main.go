package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/blosse/dumdrum/samples"
	"github.com/blosse/dumdrum/sequencer"
)

var bpmFlag = flag.Int("bpm", 120, "Set BPM")
var patternFlag = flag.String("pattern", "basic_rock", "Select drum pattern")
var swingFlag = flag.Int("swing", 0, "Set swing (0-100)")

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
	bpm := *bpmFlag
	swing := float32(*swingFlag / 100)
	sampleRate := sampleMap["Kick"].Buffer.Format().SampleRate
	params := sequencer.PlaybackParams{
		Seq: seq,
		Bpm: bpm,
		Swing: swing,
		SampleRate: sampleRate,
	}
		 
	go sequencer.Playback(&params, &seq)
	fmt.Println("Hit enter to stop.")
	fmt.Scanln()
}
