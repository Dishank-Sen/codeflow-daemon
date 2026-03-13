package router

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"

	"github.com/Dishank-Sen/codeflow-daemon/utils"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
	"github.com/lesismal/arpc"
)

type ChallengeResponse struct {
	Challenge string `json:"challenge"`
}

type VerifyResponse struct {
	Message string `json:"message"`
}

type loginRequest struct{
	UserName string
}

type loginResponse struct{
	Status int16
	Message string
}

func (r *Router) Login(ctx *arpc.Context) {
	var req loginRequest
	if err := json.Unmarshal(ctx.Message.Data(), &req); err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}

	body := map[string]string{
		"userName": req.UserName,
	}

	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(
		"http://localhost:3000/api/v1/auth/challenge",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)

	if err != nil {
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}

	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)

	var challengeRes ChallengeResponse
	json.Unmarshal(data, &challengeRes)

	challenge := challengeRes.Challenge
	cypher, err := SignChallenge(challenge)
	if err != nil{
		logger.Error(err.Error())
		r.errorRes(ctx)
		return
	}

	verifyPayload := map[string]string{
		"userName": req.UserName,
		"cypher":   cypher,
	}

	verifyJSON, _ := json.Marshal(verifyPayload)

	verifyResp, err := http.Post(
		"http://localhost:3000/api/v1/auth/verifyChallenge",
		"application/json",
		bytes.NewBuffer(verifyJSON),
	)

	if err != nil {
		ctx.Error(err)
		return
	}

	defer verifyResp.Body.Close()

	verifyData, _ := io.ReadAll(verifyResp.Body)

	var verifyRes VerifyResponse
	json.Unmarshal(verifyData, &verifyRes)
	
	res := loginResponse{
		Status: int16(verifyResp.StatusCode),
		Message: verifyRes.Message,
	}

	ctx.Write(res)
}

func SignChallenge(challenge string) (string, error) {
	signer, err := utils.GetPrivateKey()
	if err != nil {
		return "", err
	}

	sig, err := signer.Sign(nil, []byte(challenge))
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(sig.Blob), nil
}