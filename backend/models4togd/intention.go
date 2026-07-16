package models4togd

type Likelihood = string

const (
	LikelihoodNo       = "no"
	LikelihoodUnlikely = "unlikely"
	LikelihoodMaybe    = "maybe"
	LikelihoodLikely   = "likely" // e.g. "probably"
	LikelihoodYes      = "yes"
)

var LikelihoodEmojis = map[string]string{
	LikelihoodNo:       "⛔",
	LikelihoodUnlikely: "😕",
	LikelihoodMaybe:    "🤷",
	LikelihoodLikely:   "🤞",
	LikelihoodYes:      "✅",
}
