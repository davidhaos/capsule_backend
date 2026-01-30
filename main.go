package main

import (
	//"context"
	//"fmt"
	//"log"
	"net/http"

	//"github.com/aws/aws-sdk-go-v2/config"
	//"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {

	//ctx := context.Background()
	//cfg, err := config.LoadDefaultConfig(ctx)
	//if err != nil {
	//	log.Fatal(err)
	//}

	//s3Client := s3.NewFromConfig(cfg)

	//out, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	//if err != nil {
	//	log.Fatal(err)
	//}

	//for _, b := range out.Buckets {
	//	fmt.Println(*b.Name)
	//}

	//bucketName := "dancingsalsavideos"

	//out2, err := s3Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
	//	Bucket: &bucketName,
	//})

	//if err != nil {
	//	log.Fatal(err)
	//}

	//fmt.Print("Hello\n")
	//for _, obj := range out2.Contents {
	//	fmt.Printf("%s (%d bytes)\n", *obj.Key, obj.Size)
	//}

	e := echo.New()
	e.Use(middleware.RequestLogger())

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!")
	})

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

// Git rules
// require commit message format with JIRA.

// EPIC 1: Login sytem
// Create endpoints to allow REST LOGIN using JWT tokens for authentication

// EPIC 2: Git AWS workflow / Deploy ec3 / beanstalk
// have code deploy into a server you can POST/GET from (PROD)
// ENV should have secret keys and logins to AWS in secret (ie not in code, just loads it in)

// EPIC 3: Save data to S3
// create endpoint that receives file to save into s3.
// start with png file.

// ideas

// have tool be your default access tool to your aw3 cloud resources.
// Have app do all the things you want it to do unpaid (other than cloud resources)
// have private endpoints with login system to save into your own bucket photos and videos.
// this should be eventually accessed through your phone app.

// idea saving videos from phone to s3 bucket
// create own video saving solution for saving dancing videos.
// precursor to learning to feed videos to machine ai or capsule.
// can you feed it first a video from a website as a png to start. then try videos.
// can be through app later, first focus on receiving data thena bout sending it in the right console (phone)
//https://aws.amazon.com/blogs/compute/uploading-to-amazon-s3-directly-from-a-web-or-mobile-application/
