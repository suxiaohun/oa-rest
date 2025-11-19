package ai

import (
	"context"
	"errors"
	"gitee.com/darkeva/ai-nova/proto"
)

func GenMeetingMinutes(audioUrl string) (string, error) {
	ctx := context.Background()
	client := clientPool.Get()
	defer clientPool.Put(client)

	resp, err := client.ProcessRecording(ctx, &proto.ProcessRequest{AudioUrl: audioUrl})
	if err != nil {
		return "", err
	}

	if resp.Success {
		return resp.Result, nil
	} else {
		return "", errors.New(resp.Message)
	}
}

func QA(userPrompt, systemPrompt string) (string, error) {
	ctx := context.Background()
	client := clientPool.Get()
	defer clientPool.Put(client)

	resp, err := client.QA(ctx, &proto.QARequest{UserPrompt: userPrompt, SystemPrompt: systemPrompt})
	if err != nil {
		return "", err
	}

	if resp.Success {
		return resp.Result, nil
	} else {
		return "", errors.New(resp.Message)
	}
}
