package mooer

// Здесь описывается отображение абстрактных параметров PresetState на
// реальные MIDI CC/PC для Mooer GE200.
//
// ВАЖНО: значения CC и Program пока примерные (0), их нужно заполнить
// по MIDI implementation chart из мануала GE200.

// ccParamMapping описывает один параметр, управляемый через CC.
type ccParamMapping struct {
	Block    string
	Param    string
	CC       uint8
	MinValue float64 // нормализованный 0.0
	MaxValue float64 // нормализованный 1.0
}

var ge200CCParams = []ccParamMapping{
	// TODO: заполнить CC номерами из мануала GE200.
	// Примеры (CC значения условные, заменить на реальные):
	{Block: "amp", Param: "gain", CC: 20, MinValue: 0, MaxValue: 1},
	{Block: "amp", Param: "bass", CC: 21, MinValue: 0, MaxValue: 1},
	{Block: "amp", Param: "mid", CC: 22, MinValue: 0, MaxValue: 1},
	{Block: "amp", Param: "treble", CC: 23, MinValue: 0, MaxValue: 1},
	{Block: "amp", Param: "presence", CC: 24, MinValue: 0, MaxValue: 1},
	{Block: "amp", Param: "level", CC: 25, MinValue: 0, MaxValue: 1},

	{Block: "reverb", Param: "mix", CC: 30, MinValue: 0, MaxValue: 1},
	{Block: "delay", Param: "mix", CC: 31, MinValue: 0, MaxValue: 1},
	{Block: "delay", Param: "feedback", CC: 32, MinValue: 0, MaxValue: 1},
}

// findCCMapping ищет маппинг для конкретного блока/параметра.
func findCCMapping(block, param string) *ccParamMapping {
	for i := range ge200CCParams {
		m := &ge200CCParams[i]
		if m.Block == block && m.Param == param {
			return m
		}
	}
	return nil
}
