package repository

import "encoding/base64"

type dataRepository struct {
	key string
}

func NewDataRepository(key string) *dataRepository {
	return &dataRepository{key: key}
}
func xorProcess(text, key string) string {
	result := make([]byte, len(text))
	keyLen := len(key)
	for i := 0; i < len(text); i++ {
		result[i] = text[i] ^ key[i%keyLen]
	}
	return string(result)
}
func (r *dataRepository) SendData(data string) string {
	raw := xorProcess(data, r.key)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}
func (r *dataRepository) GetData(data string) string {
	raw, _ := base64.StdEncoding.DecodeString(data)
	return xorProcess(string(raw), r.key)
}
