package main

import(
    "github.com/u2takey/ffmpeg-go"
)

type Utterance struct{
	text string;

	sfx  ffmpeg_go.Stream;
	answers []Answer;
	defaultNext *Utterance;
}

type Answer struct{
	text string;
	next *Utterance;
}