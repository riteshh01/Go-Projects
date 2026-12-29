// review dena movie ko

package req_dto

type CreateReviewRequest struct {
	Rating float64 `json:"rating"`
	Review string `json:"review"`
}

