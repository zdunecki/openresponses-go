package responses

import "github.com/zdunecki/openresponses-go/v3/v3/internal/apijson"

func init() {
	apijson.RegisterNullableDiscriminator[ResponseInputItemItemReferenceParam]()
}
