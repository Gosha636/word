package core_provider

import (
	"context"
	"time"
	"word/internal/app/domain/token"
	"word/internal/app/domain/topic"
	providerhelpers "word/internal/pkg/provider-helpers"
)

func (prv *CoreProvider) GetTokenWithContext(ctx context.Context, text string) (token.TokensWithContext, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req := providerhelpers.CreateRequest(ctx, prv.client, prv.config.Endpoints.TokensWithContext)

	filter := textDTO{
		Text: text,
	}

	var tokensWithContext token.TokensWithContext

	req.
		SetBody(filter).
		ForceContentType("application/json").
		SetResult(&tokensWithContext)

	resp, err := req.Send()
	if err != nil {
		return token.TokensWithContext{}, err
	}

	err = providerhelpers.ValidateStatusCode(resp.StatusCode(), resp.Body())
	if err != nil {
		return token.TokensWithContext{}, err
	}

	return tokensWithContext, nil
}

func (prv *CoreProvider) GetTokens(ctx context.Context, text string) (token.Tokens, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req := providerhelpers.CreateRequest(ctx, prv.client, prv.config.Endpoints.TokensWithContext)

	filter := textDTO{
		Text: text,
	}

	var tokens token.Tokens

	req.
		SetBody(filter).
		ForceContentType("application/json").
		SetResult(&tokens)

	resp, err := req.Send()
	if err != nil {
		return token.Tokens{}, err
	}

	err = providerhelpers.ValidateStatusCode(resp.StatusCode(), resp.Body())
	if err != nil {
		return token.Tokens{}, err
	}

	return tokens, nil
}

func (prv *CoreProvider) FilterByTopic(ctx context.Context, filter topic.Filter) (topic.Filtered, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req := providerhelpers.CreateRequest(ctx, prv.client, prv.config.Endpoints.FilterByTopic)

	var filtered topic.Filtered

	req.
		SetBody(filter).
		ForceContentType("application/json").
		SetResult(&filtered)

	resp, err := req.Send()
	if err != nil {
		return topic.Filtered{}, err
	}

	err = providerhelpers.ValidateStatusCode(resp.StatusCode(), resp.Body())
	if err != nil {
		return topic.Filtered{}, err
	}

	return filtered, nil
}

func (prv *CoreProvider) EmbeddingByLemmas(ctx context.Context, lemmas []string) ([]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req := providerhelpers.CreateRequest(ctx, prv.client, prv.config.Endpoints.EncodeLemmas)

	_lemmasDTO := lemmasDTO{
		Lemmas: lemmas,
	}

	var _embeddingDTO embeddingDTO

	req.
		SetBody(_lemmasDTO).
		ForceContentType("application/json").
		SetResult(&_embeddingDTO)

	resp, err := req.Send()
	if err != nil {
		return nil, err
	}

	err = providerhelpers.ValidateStatusCode(resp.StatusCode(), resp.Body())
	if err != nil {
		return nil, err
	}

	return _embeddingDTO.Embedding, nil
}
