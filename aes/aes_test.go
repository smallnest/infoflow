package aes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_AES(t *testing.T) {
	originalText := "hi classmate"

	key := "96Y9Ja02DB9ndicAimsFiD"

	cryptoText, err := Encrypt(key, originalText)
	assert.NoError(t, err)

	decryptedText, err := Decrypt(key, cryptoText)
	assert.NoError(t, err)
	assert.Equal(t, originalText, decryptedText)
}

func Test_TestData(t *testing.T) {
	key := "96Y9Ja02DB9ndicAimsFiD"

	decryptedText, err := Decrypt(key, "nQlMbovD63vlbPYE_ULyxg")
	assert.NoError(t, err)
	assert.Equal(t, "HelloWorld", decryptedText)
}

func TestAESECB(t *testing.T) {
	testCases1 := []struct {
		raw string
		enc string
	}{
		{
			raw: "",
			enc: "",
		},
		{
			raw: "abc",
			enc: "wDxFuBy2kbryqs6VFbT2uQ",
		},
		{
			raw: "hello world",
			enc: "8ahW3RrtixEhkfvyJgkf6g",
		},
		{
			raw: `{"eventtype":"MESSAGE_RECEIVE","agentid":572,"groupid":6414054,"corpid":"hi53Ldm7uvm7zopMha","message":{"header":{"fromuserid":"aizhendong","toid":6414054,"totype":"GROUP","msgtype":"MIXED","clientmsgid":1658198810694,"messageid":1738747476749437856,"msgseqid":"","compatible":"","offlinenotify":"","extra":"","servertime":1658198811312,"clienttime":1658198811292,"updatetime":0},"body":[{"type":"command","commandname":"block"},{"type":"TEXT","content":" xxxxxx"}]},"time":1658198811359,"fromid":1680390671,"opencode":"4#Xa9dVjxVsseNS729YHnReTTKFZSNbhHf5xNQpw0Iqco="}`,
			enc: `58HF2z16b5sAJMjx771Pcl0EPbX9BGG0J2RZh3bcLZrbDpHWV2wxbidDV9uG5Ie_2eAqQVFSxSFJrPBZEz93N19JMDZHqAEef9mshgpmevCKJRFndnAQsKqitAiB73d7QW2vwO_vKR2Is9NVSH-pocDR_NpqMnhwheGt675-xmfqYPoNWdIzUZqXLX4GclK0pFKbMpSzjap-5AZJs8KqN9KpfH6tLF-HE93ctKjMdycm2hshUqs5FDGY6Gj7-vzImrA8TglNy2C35jWztR5FllyyQy96Uos3KuHO9zdGglPcjY_fxrAlTksTvFTJXhud80d-LLa2dF-195iRL31c-z_uOYADLux6hvt3Y9QIIxf8U4qQNIkn81Wx3u0SFIoQ6WadN583plvgbklPvJW-SPQfSiaj8fP58d2gIkhaItbo__Ro6Mr6-_0tuVlb79nskxP3nqhj7D3hEfcHaryt7fm6fHCBzb76U7G3Ht6Yz_Mj3ikkgj2pNM5eITZt73KBI2V-jdz62oYMNo9ONs8DoJI9-MApceu7RPi630RhdLWKIDmj5V0-evI5GzJwdU42Xra5t8W2ng0a1FqVFxQCotT6fO0QaE-itZE3ZH-wCPOHpzHppJ9TtOna_ADM5FfgCNFh2G-s0FfFqLGenhfxlDVTdjtHUgtzO-IcjhhuEUURH2ZGa_wJL4Lr--g5IK94K20tilwWm78WAOGw8I2ak4evMaTCB5yAj99cqk4SLOIB6wNuaLYMkjzT7NPezKuD`,
		},
		{
			raw: `{"eventtype":"MESSAGE_RECEIVE","agentid":572,"groupid":6414054,"corpid":"hi53Ldm7uvm7zopMha","message":{"header":{"fromuserid":"aizhendong","toid":6414054,"totype":"GROUP","msgtype":"MIXED","clientmsgid":1658231137788,"messageid":1738781374475783086,"msgseqid":"","compatible":"","offlinenotify":"","extra":"","servertime":1658231138704,"clienttime":1658231138683,"updatetime":0},"body":[{"type":"command","commandname":"block"},{"type":"TEXT","content":" xxx is"}]},"time":1658231138750,"fromid":1680390671,"opencode":"4#9aQw/oX9vJ01rMQ3dFgWV8xWlM7MQU7WM6FaT9jpkGk="}`,
			enc: `58HF2z16b5sAJMjx771Pcl0EPbX9BGG0J2RZh3bcLZrbDpHWV2wxbidDV9uG5Ie_2eAqQVFSxSFJrPBZEz93N19JMDZHqAEef9mshgpmevCKJRFndnAQsKqitAiB73d7QW2vwO_vKR2Is9NVSH-pocDR_NpqMnhwheGt675-xmfqYPoNWdIzUZqXLX4GclK0pFKbMpSzjap-5AZJs8KqN9KpfH6tLF-HE93ctKjMdycm2hshUqs5FDGY6Gj7-vzImrA8TglNy2C35jWztR5Flic_r2yREbu9ZvRKK-fwJzOrJh8s6hrJpCbV9SEP6qhUH0wqlDzJi-pFTxEA9Iz_vz_uOYADLux6hvt3Y9QIIxf8U4qQNIkn81Wx3u0SFIoQ6WadN583plvgbklPvJW-SPQfSiaj8fP58d2gIkhaItZFEk2uTi5ZcGLDBQuQg1xqkxP3nqhj7D3hEfcHaryt7Q5nS00hleF5AEIcmcw1-PYj3ikkgj2pNM5eITZt73KBI2V-jdz62oYMNo9ONs8DoJI9-MApceu7RPi630RhdLWKIDmj5V0-evI5GzJwdU42Xra5t8W2ng0a1FqVFxQCosrHu-6kZleK0NwnSba8Ri9jwki5audzdHB1f8nq8l_qCP2BA0iU1bsZ8cIop0tYvTVTdjtHUgtzO-IcjhhuEUVV33zVW-ljylZgvvpyc7q_Q7qeAdMEv_cWhRtqywSO2FGAPIw8dvFhS8DBryGfMzKNSXjzlI-1ZuRt2SxNFzfD`,
		},
	}

	for _, c := range testCases1 {
		key := "8uaq0OLusUGReL8LYhIBaO"
		cryptoText, err := HiEncrypt(key, c.raw)
		assert.NoError(t, err)
		assert.Equal(t, c.enc, cryptoText)
		decryptedText, err := HiDecrypt(key, cryptoText)
		assert.NoError(t, err)
		assert.Equal(t, c.raw, decryptedText)
	}
}
