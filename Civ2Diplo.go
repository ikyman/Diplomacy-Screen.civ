package main

import(
    "fmt"
    "github.com/u2takey/ffmpeg-go"
)

var (
    ASSUMED_TILE_SQUARE_DIM = 64;

    DEFAULT_EXPORT_WIDTH = 960;
    DEFAULT_EXPORT_HEIGHT = 540;
)


func main(){
    tilesX := DEFAULT_EXPORT_WIDTH / ASSUMED_TILE_SQUARE_DIM + 1;
    tilesY := DEFAULT_EXPORT_HEIGHT / ASSUMED_TILE_SQUARE_DIM + 1;
    // loop repeats the PNG without moving timestamps. setpts gives each
    // cell a time, tile emits one frame per grid, and fps holds it.
    lavfi := fmt.Sprintf(
        "movie=filename=Assets/DiploScreenBG.png,scale=%d:%d,loop=loop=-1:size=1:start=0,setpts=N/(25*TB),tile=%dx%d,crop=%d:%d:0:0,fps=25,format=yuv420p",
        ASSUMED_TILE_SQUARE_DIM,
        ASSUMED_TILE_SQUARE_DIM,
        tilesX,
        tilesY,
        DEFAULT_EXPORT_WIDTH,
        DEFAULT_EXPORT_HEIGHT,
    );
    fmt.Println(lavfi)

    err := ffmpeg_go.Input(lavfi, ffmpeg_go.KwArgs{"f": "lavfi"}).
        Output("./Builds/out1.mp4", ffmpeg_go.KwArgs{"t": "55", "r": "25", "pix_fmt": "yuv420p"}).
        OverWriteOutput().
        ErrorToStdOut().
        Run();

    if err != nil {
        fmt.Printf("Failed to run ffmpeg: %v\n", err);
    }
    



    /*err := ffmpeg_go.Input("./Assets/Despotism.png", ffmpeg_go.KwArgs{"stream_loop":"-1"}).
        Output("./Builds/out1.mp4", ffmpeg_go.KwArgs{"t": "55"}).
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