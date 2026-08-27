package main

import(
    "fmt"
    "github.com/u2takey/ffmpeg-go"
)


func main(){
	fmt.Println("Golang Set Up! ")
	fmt.Println("My \"Video Driver\" Options seem to be: ")
	fmt.Println("Vanilagy: Turbores. This is heavily Apple-based.")
    fmt.Println("It is written in Typescript & Zig, so it Shouuuld work anywhere. Right?")
    fmt.Println("That being said, the example webpage doesn't take mp4. https://turbores.pages.dev/")
    fmt.Println("ffmpeg: Reliable, & Ubiquitious. Lacks the Rebel Flair, though.")
    // show watermark with size 64:-1 in the top left corner after seconds 1
    err := ffmpeg_go.Input("./Assets/Despotism.png", ffmpeg_go.KwArgs{"stream_loop":"-1"}).
        Output("./out1.mp4", ffmpeg_go.KwArgs{"t": "55"}).
        Run();
    fmt.Println("Does this Doubleing up work ala python?", err);

    /*err := ffmpeg.Filter([]*ffmpeg.Stream)
    err := ffmpeg.Filter(
        []*ffmpeg.Stream{
            ffmpeg.Input("./sample_data/in1.mp4"),
            overlay,
        }, "overlay", ffmpeg.Args{"10:10"}, ffmpeg.KwArgs{"enable": "gte(t,1)"}).
        Output("./out1.mp4");
    */

}