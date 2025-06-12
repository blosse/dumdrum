package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/speaker"
	"github.com/gopxl/beep/wav"
)

var bpmFlag = flag.Int("bpm", 120, "Set BPM")

type DrumSample struct {
	Buffer *beep.Buffer
	Format beep.Format
	Streamer beep.Streamer
}

func LoadSample(path string) (*DrumSample, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	streamer, format, err := wav.Decode(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	defer streamer.Close()

	buffer := beep.NewBuffer(format)
	buffer.Append(streamer)
	
	drumSample := DrumSample{
		Buffer: buffer,
		Format: format,
	}

	return &drumSample, nil
}

func main() {
	// Make oompa-oompa noises here
	flag.Parse()
	bKick, err := LoadSample("samples/Kick.wav")
	if err != nil {
		log.Fatal(err)
	}
	bSnare, err := LoadSample("samples/Snare.wav")
	if err != nil {
		log.Fatal(err)
	}
	bHat, err := LoadSample("samples/HiHat.wav")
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
