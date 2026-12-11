package instruments

import (
	"testing"

	"github.com/mikebharris/music/music"
	"github.com/stretchr/testify/assert"
)

func Test_ShouldReturnAViolin(t *testing.T) {
	// Given

	// a violin has a scale length and a fingerboard, but no frets
	// so what does scale length belong to?  not the fretboard
	// and perhaps fretboard is a fingerboard, right?
	// and what about a taegelharpa that has no fingerboard?
	// on a fretless instrument, the fingerboard is an unimportant factor

	// When
	instrument := NewStringInstrument("violin").withScaleLength(400.00)
	instrument.addCourse(1, "E5")
	instrument.addCourse(2, "A4")
	instrument.addCourse(3, "D4")
	instrument.addCourse(4, "G3")

	// Then
	assert.Equal(t, "violin", instrument.Name)
	assert.Equal(t, 4, len(instrument.Courses))
}

func Test_ShouldReturnABogStandardSixStringGuitarIn12EDO(t *testing.T) {
	// Given
	// When
	instrument := NewFrettedStringInstrument("guitar").
		withFretboard(
			NewTemperedFretboard().
				withScaleLength(600.00).
				withScale(music.NewEqualTemperamentScale(12)).withFrettingStrategy(chromaticFrettingStrategy),
		)
	instrument.addCourse(1, "E4")
	instrument.addCourse(2, "B3")
	instrument.addCourse(3, "G3")
	instrument.addCourse(4, "D3")
	instrument.addCourse(5, "A2")
	instrument.addCourse(6, "E2")

	// Then
	assert.Equal(t, "guitar", instrument.Name)
	assert.Equal(t, 12, len(instrument.computeFretPositions()))
	assert.Equal(t, 6, len(instrument.Courses))
	assert.Equal(t, Course{
		Number:     uint8(1),
		Length:     600.00,
		OpenTuning: "E4",
	}, instrument.Courses[0])

	// test notes and labels on specific course
	// would this return the note name "E", the interval to open 1/1, the relative pitch "E4", the frequency (?), cents (0)
	//assert.Equal(t, "E", instrument.noteAt(1, 0))
}

func Test_ShouldReturnADiatonicallyFrettedAppalachianDulcimerIn12EDO(t *testing.T) {
	// Given
	// When
	instrument := NewFrettedStringInstrument("dulcimer").
		withFretboard(
			NewTemperedFretboard().
				withScaleLength(600.00).
				withScale(music.NewEqualTemperamentScale(12)).withFrettingStrategy(mixolydianFrettingStrategy),
		)
	instrument.addCourse(1, "D3")
	instrument.addCourse(2, "A3")
	instrument.addCourse(3, "D4")

	// Then
	assert.Equal(t, "dulcimer", instrument.Name)
	assert.Equal(t, 7, len(instrument.computeFretPositions()))
}

func Test_ShouldReturnADiatonicallyFrettedAppalachianDulcimerWithASixAndAHalfFretIn12EDO(t *testing.T) {
	// Given
	frettingStrategyForSixAndAHalfFretDulcimer := func(fretNumber uint8) bool {
		if diatonicFretMap(int(fretNumber), music.MixolydianMode) || fretNumber == 11 {
			return true
		}
		return false
	}

	instrument := NewFrettedStringInstrument("dulcimer").
		withFretboard(
			NewTemperedFretboard().
				withScaleLength(600.00).
				withScale(music.NewEqualTemperamentScale(12)).
				withFrettingStrategy(frettingStrategyForSixAndAHalfFretDulcimer),
		)

	// When
	frets := instrument.computeFretPositions()

	// Then
	assert.Equal(t, 8, len(frets))
	assert.Equal(t, float64(1100), frets[6].Cents)
}

func Test_ShouldReturnAGitternInPythagoreanTuning(t *testing.T) {
	// Given
	// When
	instrument := NewFrettedStringInstrument("gittern").
		withFretboard(
			NewJustFretboard().
				withScaleLength(320.00).
				withScale(music.NewPythagoreanScale()).withFrettingStrategy(chromaticFrettingStrategy),
		)
	instrument.addCourse(1, "E4")
	instrument.addCourse(2, "B3")
	instrument.addCourse(3, "G3")
	instrument.addCourse(4, "D3")

	// Then
	assert.Equal(t, "gittern", instrument.Name)
	frets := instrument.computeFretPositions()
	assert.Equal(t, 13, len(frets)) // Aug4 and Dim5
	assert.Equal(t, 4, len(instrument.Courses))
}

func Test_ShouldReturnTwangyWhichIsAThreeStringGuitarInFiveLimitJustIntonationWithIonianDiatonicFretting(t *testing.T) {
	// Given
	instrument := NewFrettedStringInstrument("twangy").
		withFretboard(
			NewJustFretboard().
				withScaleLength(600.00).
				withScale(music.NewJustIntonationChromaticScaleWithLimit(5)).withFrettingStrategy(ionianFrettingStrategy),
		)

	// When
	frets := instrument.computeFretPositions()

	// Then
	assert.Equal(t, "twangy", instrument.Name)
	assert.Equal(t, 7, len(frets))
	assert.Equal(t, "15:8", frets[5].Interval)
}
