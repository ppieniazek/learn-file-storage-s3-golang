package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/database"
)

func generatePresignedURL(s3Client *s3.Client, bucket, key string, expireTime time.Duration) (string, error) {
	s3PresignClient := s3.NewPresignClient(s3Client)
	presignedRequest, err := s3PresignClient.PresignGetObject(context.Background(), &s3.GetObjectInput{
		Bucket: new(bucket),
		Key:    new(key),
	}, s3.WithPresignExpires(expireTime))
	if err != nil {
		return "", err
	}
	return presignedRequest.URL, nil
}

func (cfg *apiConfig) dbVideoToSignedVideo(video database.Video) (database.Video, error) {
	if video.VideoURL == nil {
		return video, nil
	}
	urlSplit := strings.Split(*video.VideoURL, ",")
	if len(urlSplit) != 2 {
		return video, errors.New("Invalid video url")
	}
	bucket, key := urlSplit[0], urlSplit[1]
	presignedURL, err := generatePresignedURL(cfg.s3Client, bucket, key, time.Minute*5)
	if err != nil {
		return video, err
	}
	video.VideoURL = new(presignedURL)
	return video, nil
}
