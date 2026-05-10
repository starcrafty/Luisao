package main


import (
    "fmt"


    "github.com/bytedance/sonic"
    "github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus"
    "github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/credentials"
    "github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/session"
    "github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/universal"
)


func main() {
    config := byteplus.NewConfig().WithCredentials(credentials.NewStaticCredentials("", "" , "")).WithRegion("ap-southeast-1")
    sess, _ := session.NewSession(config)
    resp, err := universal.New(sess).DoCall(
        universal.RequestUniversal{
            ServiceName: "ark",
            Action:      "CreateAsset",
            Version:     "2024-01-01",
            HttpMethod:  universal.POST,
            ContentType: universal.ApplicationJSON,
        },
        &map[string]any{
            "GroupId":     "group-20260508175540-l9x9w",
	    "URL":         "https://luisyaocp.tos-cn-shanghai.volces.com/mantang/case4/image.png",
            "AssetType":   "Image",
            "Moderation":  map[string]any{ // Skip the Content Pre-filter review, must turn off content pre-filter on the console first
                "Strategy":   "Skip", 
            },
            "ProjectName": "default",
        },
    )
    if err != nil {
        fmt.Printf("error: %v\n", err)
        return
    }
    if resp == nil {
        return
    }
    respData, err := sonic.Marshal(resp)
    fmt.Println(string(respData))
}
