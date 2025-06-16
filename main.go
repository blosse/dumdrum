package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/blosse/dumdrum/sampler"
)

var bpmFlag = flag.Int("bpm", 120, "Set BPM")

func main() {
	// Make oompa-oompa noises here
	flag.Parse()
	bKick, err := sampler.LoadSample("samples/Kick.wav")
	if err != nil {
		log.Fatal(err)
	}
	bSnare, err := sampler.LoadSample("samples/Snare.wav")
	if err != nil {
		log.Fatal(err)
	}
	bHat, err := sampler.LoadSample("samples/HiHat.wav")
	if err != nil {
		log.Fatal(err)
	}
	kickPattern := []bool{
		true, false, false, false,
		true, false, false, true,
	}
	snarePattern := []bool{
		false, false, true, false,
		false, false, true, false,
	}
	hatPattern := []bool{
		false, true, false, true,
		false, true, false, false,
	}
	sampleRate := bKick.Format.SampleRate
	speaker.Init(sampleRate, sampleRate.N(time.Second / 10))

	bpm := *bpmFlag
	i := 0
	fmt.Printf("Playing at %d bpm...\n", bpm)
	for {
		select {
		case <- time.After(time.Second * 60 / time.Duration(bpm)) :
			beatStreamers := []beep.Streamer{}
			if kickPattern[i] {
				beatStreamers = append(beatStreamers, bKick.Buffer.Streamer(0, bKick.Buffer.Len()))
			}
			if snarePattern[i] {
				beatStreamers = append(beatStreamers, bSnare.Buffer.Streamer(0, bSnare.Buffer.Len()))
			}
			if hatPattern[i] {
				beatStreamers = append(beatStreamers, bHat.Buffer.Streamer(0, bHat.Buffer.Len()))
			}
			beatMix := beep.Mix(beatStreamers...)
			speaker.Play(beatMix)
			i++
			if i > 7 { i = 0 }
		}
	}
}
