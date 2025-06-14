package testfixtures

import (
	"time"

	"golang.org/x/oauth2"
)

// todo : should this return token, error?
func ValidToken() (*oauth2.Token, error) {
	return &oauth2.Token{
		AccessToken:  "BQAvj2CVGp65bZKztqOmV7sytwekn2HuF1vWbTlFAapU3x_5C7h-ag2OLL30mgCsZ8pbXq3iPFsESNLAr82pAx5ELLbHD_qUgOfoQ-X1Hk_shFieDtHGHq9FmgDgBMSqi2cuiC2JIiIFei3yK-LNpHgkSuPE3ZSmdRLlRptZPV9W4ktKmPYlDTIpyt2OvpdUHyfgC1_jOtF9_C8bTKkSkkryQpo9QZf5RSRqKqdv",
		TokenType:    "Bearer",
		RefreshToken: "AQD7H21qLIDxvfE7PoplpvrJRCuOrXngMZrd7gcT3nVuiZRyXYxxEtZK2sCRBWK-4orugJghX0cJEerKwl-2V1vORZ0Yx2Pjba-aUvoTO0Vho3yuunZrtJYqxFrgrJLGKs4",
		Expiry:       time.Unix(1749910207, 0),
	}, nil
}
