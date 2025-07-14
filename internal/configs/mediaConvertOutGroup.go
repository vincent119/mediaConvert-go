package configs

type OutputGroup struct {
	Name                string              `mapstructure:"Name" json:"name"`
	Outputs             []Output            `mapstructure:"Outputs" json:"outputs"`
	OutputGroupSettings OutputGroupSettings `mapstructure:"OutputGroupSettings" json:"outputGroupSettings"`
}

// type Output struct {
// 	Name string `mapstructure:"Name" json:"name"`
// }

type OutputGroupSettings struct {
	Type             string          `mapstructure:"Type" json:"Type"`
	HlsGroupSettings HlsGroupSetting `mapstructure:"HlsGroupSettings" json:"HlsGroupSettings"`
}

type HlsGroupSetting struct {
	SegmentLength        int    `mapstructure:"SegmentLength" yaml:"SegmentLength" json:"SegmentLength"`
	SegmentLengthControl string `mapstructure:"SegmentLengthControl" yaml:"SegmentLengthControl" json:"SegmentLengthControl"`
	Destination          string `mapstructure:"Destination" yaml:"Destination" json:"Destination"`
	MinSegmentLength     int    `mapstructure:"MinSegmentLength" yaml:"MinSegmentLength" json:"MinSegmentLength"`
	SegmentControl       string `mapstructure:"SegmentControl" yaml:"SegmentControl" json:"SegmentControl"`
}

type Output struct {
	ContainerSettings   ContainerSettings    `mapstructure:"ContainerSettings" json:"ContainerSettings"`
	VideoDescription    *VideoDescription    `mapstructure:"VideoDescription,omitempty" json:"VideoDescription,omitempty"`
	AudioDescriptions   []AudioDescription   `mapstructure:"AudioDescriptions,omitempty" json:"AudioDescriptions,omitempty"`
	OutputSettings      OutputSettings       `mapstructure:"OutputSettings" json:"OutputSettings"`
	NameModifier        string               `mapstructure:"NameModifier" json:"NameModifier"`
	CaptionDescriptions []CaptionDescription `mapstructure:"CaptionDescriptions,omitempty" json:"CaptionDescriptions,omitempty"`
}

type ContainerSettings struct {
	Container    string   `mapstructure:"Container" json:"Container"`
	M3U8Settings struct{} `mapstructure:"M3U8Settings" json:"M3U8Settings"`
}

type VideoDescription struct {
	Width         int           `mapstructure:"Width" json:"Width"`
	Height        int           `mapstructure:"Height" json:"Height"`
	CodecSettings CodecSettings `mapstructure:"CodecSettings" json:"CodecSettings"`
	VideoPreprocessors VideoPreprocessors `mapstructure:"VideoPreprocessors,omitempty" json:"VideoPreprocessors,omitempty"`
}

type VideoPreprocessors struct {
	ImageInserter ImageInserter `mapstructure:"ImageInserter,omitempty" json:"ImageInserter,omitempty"`
}

type ImageInserter struct {
	 InsertableImages []InsertableImage `mapstructure:"InsertableImages,omitempty" json:"InsertableImages,omitempty"`
}

type InsertableImage struct {
  Duration            int    `mapstructure:"Duration" json:"Duration"`
  Width               int    `mapstructure:"Width" json:"Width"`
  Height              int    `mapstructure:"Height" json:"Height"`
  ImageX              int    `mapstructure:"ImageX" json:"ImageX"`
  ImageY              int    `mapstructure:"ImageY" json:"ImageY"`
  Opacity             int    `mapstructure:"Opacity" json:"Opacity"`
  FadeIn              int    `mapstructure:"FadeIn" json:"FadeIn"`   
  FadeOut             int    `mapstructure:"FadeOut" json:"FadeOut"`
  Layer               int    `mapstructure:"Layer" json:"Layer"`
  ImageInserterInput  string `mapstructure:"ImageInserterInput" json:"ImageInserterInput"`
}

type CodecSettings struct {
	Codec        string        `mapstructure:"Codec" json:"Codec"`
	H264Settings *H264Settings `mapstructure:"H264Settings,omitempty" json:"H264Settings,omitempty"`
}

type H264Settings struct {
	FramerateDenominator                int    `mapstructure:"FramerateDenominator" json:"FramerateDenominator"`
	GopClosedCadence                    int    `json:"GopClosedCadence"`
	GopSize                             int    `json:"GopSize"`
	Slices                              int    `json:"Slices,omitempty"`
	MaxBitrate                          int    `json:"MaxBitrate"`
	EntropyEncoding                     string `json:"EntropyEncoding,omitempty"`
	FramerateControl                    string `json:"FramerateControl"`
	RateControlMode                     string `json:"RateControlMode"`
	QvbrSettings											  QvbrSettings `json:"QvbrSettings,omitempty"`
	FramerateNumerator                  int    `json:"FramerateNumerator"`
	MinIInterval                        int    `json:"MinIInterval"`
	AdaptiveQuantization                string `json:"AdaptiveQuantization,omitempty"`
	SceneChangeDetect                   string `json:"SceneChangeDetect"`
	QualityTuningLevel                  string `json:"QualityTuningLevel"`
	GopSizeUnits                        string `json:"GopSizeUnits"`
	NumberBFramesBetweenReferenceFrames int    `json:"NumberBFramesBetweenReferenceFrames,omitempty"`
}

type QvbrSettings struct {
	QualityLevel int `json:"QualityLevel"`
}

type AudioDescription struct {
	AudioSourceName string             `json:"AudioSourceName"`
	CodecSettings   AudioCodecSettings `json:"CodecSettings"`
}

type AudioCodecSettings struct {
	Codec       string      `json:"Codec"`
	AacSettings AacSettings `json:"AacSettings"`
}

type AacSettings struct {
	Bitrate    int    `json:"Bitrate"`
	CodingMode string `json:"CodingMode"`
	SampleRate int    `json:"SampleRate"`
}

type OutputSettings struct {
	HlsSettings struct{} `json:"HlsSettings"`
}

type CaptionDescription struct {
	CaptionSelectorName string `json:"CaptionSelectorName"`
	DestinationSettings struct {
		DestinationType           string `json:"DestinationType"`
		WebvttDestinationSettings struct {
			StylePassthrough string `json:"StylePassthrough"`
			Accessibility    string `json:"Accessibility"`
		} `json:"WebvttDestinationSettings"`
	} `json:"DestinationSettings"`
	LanguageCode        string `json:"LanguageCode,omitempty"`
	CustomLanguageCode  string `json:"CustomLanguageCode,omitempty"`
	LanguageDescription string `json:"LanguageDescription"`
}

type Input struct {
	AudioSelectors   map[string]AudioSelector   `json:"AudioSelectors"`
	VideoSelector    struct{}                   `json:"VideoSelector"`
	TimecodeSource   string                     `json:"TimecodeSource"`
	CaptionSelectors map[string]CaptionSelector `json:"CaptionSelectors"`
	FileInput        string                     `json:"FileInput"`
}

type AudioSelector struct {
	DefaultSelection string `json:"DefaultSelection"`
}

type CaptionSelector struct {
	SourceSettings struct {
		SourceType         string `json:"SourceType"`
		FileSourceSettings struct {
			SourceFile string `json:"SourceFile"`
		} `json:"FileSourceSettings"`
	} `json:"SourceSettings"`
}
