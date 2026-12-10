package instruments

import (
	"math"

	"github.com/mikebharris/music/music"
)

// three types
//
// monochord: doesn't matter if just or tempered
// tempered: number of courses unimportant, same fret spacing
// just: needs reference course, each course has potentially different fret positions
//

// so far this code deals with a monochord (or tempered)
//
// effectively it's all relevant to a) is the tuning just?  b) is it a monochord?
//

// so is a trichord just 3 monochords?
//

// type FrettedStringInstrument
// 	has Fretboard can be a TemperedFretboard or a JustFretboard
//  a TemperedFretboard has a scale and length
//  a JustFretboard has a length, scale and which course is the reference course
//  an instrument has Courses of strings
//  each course has an open tuning, number of strings, whether it's the reference course, a length, the fretting strategy for the course
//
// the generation of frets is not part of the object itself, it is a separate function
// getFretPositionsFor(Instrument)
//
// A FrettingStrategy is function ChromaticFrettingStrategy, DiatonicFrettingStrategy, CustomFrettingStrategy
//
// A DiatonicFrettingStrategy perhaps is mode-orientated (AeolianFrettingStrategy, etc)?
// A CustomFrettingStrategy allows for partial fretting and the like, and could vary per Course.
//

// monochord = FrettedStringInstrument with JustFretboard and one Course, which is the reference string
// justTrichord = FretteedStringInsrument with JustFretboard and three Courses, with the lowest string as the reference
// dulcimer = FSI with TemperedFretboard and three Courses, with no reference string, and a customFrettingStrategy
// nordicMandola = FSI with TemperedFretboard and five Courses with different string lengths and open tunings

type FrettingStrategyFn func(fretNumber uint8) bool

type Course struct {
	Number     uint8
	Length     float64
	OpenTuning string // could this be a pitch?
}

type FretSystem interface {
	//withScaleLength(float64) FretSystem
	//withScale(music.Scale) FretSystem
	//withFrettingStrategy(FrettingStrategyFn) FretSystem
}

type JustFretboard struct {
	Length          float64
	strategy        FrettingStrategyFn
	ReferenceCourse uint8
	Scale           music.JustScale
}

func (f JustFretboard) withScaleLength(l float64) JustFretboard {
	f.Length = l
	return f
}

func (f JustFretboard) withScale(scale music.JustScale) JustFretboard {
	f.Scale = scale
	return f
}

func (f JustFretboard) withFrettingStrategy(strategy FrettingStrategyFn) JustFretboard {
	f.strategy = strategy
	return f
}

type TemperedFretboard struct {
	Length   float64
	strategy FrettingStrategyFn
	Scale    music.TemperedScale
}

func (f TemperedFretboard) withScaleLength(l float64) TemperedFretboard {
	f.Length = l
	return f
}

//func (f TemperedFretboard) chromatic() TemperedFretboard {
//	f.strategy = chromaticFrettingStrategy
//	return f
//}

func (f TemperedFretboard) withScale(scale music.TemperedScale) TemperedFretboard {
	f.Scale = scale
	return f
}

func (f TemperedFretboard) withFrettingStrategy(strategy FrettingStrategyFn) TemperedFretboard {
	f.strategy = strategy
	return f
}

type FrettedStringInstrument struct {
	Name      string
	Courses   []Course
	Fretboard FretSystem
}

func (i *FrettedStringInstrument) addCourse(number uint8, tunedTo string, length ...float64) {
	var stringLength float64
	if len(length) == 0 {
		switch f := i.Fretboard.(type) {
		case TemperedFretboard:
			stringLength = f.Length
		case JustFretboard:
			stringLength = f.Length
		}
	} else {
		stringLength = length[0]
	}
	i.Courses = append(i.Courses, Course{
		Number:     number,
		Length:     stringLength,
		OpenTuning: tunedTo,
	})
}

func (i FrettedStringInstrument) withFretboard(fretboard FretSystem) FrettedStringInstrument {
	i.Fretboard = fretboard
	return i
}

func (i FrettedStringInstrument) computeFretPositions() []Fret {
	var frets []Fret
	octaves := 1
	switch f := i.Fretboard.(type) {
	case TemperedFretboard:
		for octave := range octaves {
			for i, interval := range f.Scale.Intervals() {
				if i == 0 {
					continue // skip unison on subsequent octaves
				}
				//semitone := int(math.Round(interval.ToCents() / 100))
				//if mode.IsDiatonic() && i > 0 && !diatonicFretMap(semitone, mode) {
				//	continue // skip the note if it's not in the diatonic scale
				//}
				cents := interval.ToCents() + float64(octave)*1200
				frets = append(frets, Fret{
					Position: math.Round((f.Length-(f.Length/interval.Value())/math.Pow(2, float64(octave)))*100) / 100,
					Interval: interval.String(),
					Cents:    cents,
				})
			}
		}
	case JustFretboard:
		for octave := range octaves {
			for _, interval := range f.Scale.Intervals() {
				if octave == 0 && interval == music.Unison() {
					continue // skip unison on subsequent octaves
				}
				//semitone := int(math.Round(interval.ToCents() / 100))
				//if layout.IsDiatonic() && mode.IsDiatonic() && semitone > 0 && !diatonicFretMap(semitone, mode) {
				//	continue
				//}
				// Fret position: distance from nut = ScaleLength * (1 - denom / (numer * 2^octave))
				position := f.Length * (1 - float64(interval.Denominator())/(float64(interval.Numerator())*math.Pow(2, float64(octave))))
				frets = append(frets, Fret{
					Position: math.Round(position*100) / 100,
					Comment:  interval.Name(),
					Interval: music.Octave().ToPowerOf(octave).Add(interval).String(),
					Cents:    (float64(octave) * music.Octave().ToCents()) + interval.ToCents(),
				})
			}
		}
	}
	return frets
}

func (i FrettedStringInstrument) noteAt(course int, fret int) string {
	return "E"
}

func chromaticFrettingStrategy(fretNumber uint8) bool {
	return true
}

func diatonicFrettingStrategy(fretNumber uint8) bool {
	return true
}

func dulcimerFrettingStrategy(fretNumber uint8) bool {
	switch fretNumber {
	case 2:
		return true
	case 4:
		return true
	}
	return false
}

func NewFrettedStringInstrument(name string) FrettedStringInstrument {
	return FrettedStringInstrument{
		Name: name,
	}
}

type StringInstrument struct {
	Name    string
	Length  float32
	Courses []Course
}

func (i StringInstrument) withScaleLength(l float32) StringInstrument {
	i.Length = l
	return i
}

func (i *StringInstrument) addCourse(number uint8, tunedTo string, length ...float64) {
	var stringLength float64
	i.Courses = append(i.Courses, Course{
		Number:     number,
		Length:     stringLength,
		OpenTuning: tunedTo,
	})
}

func NewStringInstrument(name string) StringInstrument {
	return StringInstrument{
		Name: name,
	}
}

func NewTemperedFretboard() TemperedFretboard {
	return TemperedFretboard{}
}

func NewJustFretboard() JustFretboard {
	return JustFretboard{}
}
