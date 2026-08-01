package ssmparams

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

type Credentials struct {
	Username string
	Token    string
}

func LoadDockerHubCredentials(ctx context.Context, region, usernameParam, tokenParam string) (Credentials, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return Credentials{}, fmt.Errorf("load aws config: %w", err)
	}
	client := ssm.NewFromConfig(cfg)
	username, err := readSecureParam(ctx, client, usernameParam)
	if err != nil {
		return Credentials{}, err
	}
	token, err := readSecureParam(ctx, client, tokenParam)
	if err != nil {
		return Credentials{}, err
	}
	return Credentials{Username: username, Token: token}, nil
}

func readSecureParam(ctx context.Context, client *ssm.Client, name string) (string, error) {
	out, err := client.GetParameter(ctx, &ssm.GetParameterInput{
		Name:           aws.String(name),
		WithDecryption: aws.Bool(true),
	})
	if err != nil {
		return "", fmt.Errorf("get ssm parameter %q: %w", name, err)
	}
	if out.Parameter == nil || out.Parameter.Value == nil || *out.Parameter.Value == "" {
		return "", fmt.Errorf("ssm parameter %q is empty", name)
	}
	return *out.Parameter.Value, nil
}
