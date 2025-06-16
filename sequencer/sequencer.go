package sequencer

import (
	"github.com/gopxl/beep"
)

type DrumSample struct {
	Buffer *beep.Buffer
	Format beep.Format
}

type Sequencer struct {
	Steps [16][]*DrumSample
}


