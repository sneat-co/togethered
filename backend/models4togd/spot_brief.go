package models4togd

// SpotBrief stores brief of a spot in UserTogetheredDbo.Spots map[string]*SpotBrief field
type SpotBrief struct {
	SpotBase

	// IsFavorite for now is always true, but we might want to add favorite spots
	IsFavorite bool `json:"isFavorite,omitempty" firestore:"isFavorite,omitempty"`

	//IsFollowed bool   `json:"isFollowed,omitempty" firestore:"isFollowed,omitempty"`
}

func (v *SpotBrief) CloneBrief() *SpotBrief {
	clone := &SpotBrief{
		SpotBase:   v.CloneBase(),
		IsFavorite: v.IsFavorite,
	}
	return clone
}

func (v *SpotBrief) Equal(other SpotBrief) bool {
	if !v.SpotBase.Equal(other.SpotBase) {
		return false
	}
	return v.IsFavorite == other.IsFavorite
}

func (v *SpotBrief) Validate() error {
	return v.SpotBase.Validate()
}
