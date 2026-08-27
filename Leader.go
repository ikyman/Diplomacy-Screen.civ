package main


type DiploLeader struct{
	fanfare: ffmpeg_go.Stream;
	bgMusic: ffmpeg_go.Stream;

	genderFemale: bool;
	name: string;
	herald: ffmpeg_go.Stream;
	government: Government;
}

type Government struct{
	governmentName: string;
	pillarImage: ffmpeg_go.Stream;
	title: string;
}