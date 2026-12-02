package model

type AgenticGoods struct {
	ReferenceGoodsId string  `json:"referenceGoodsId,omitempty"`
	GoodsName        string  `json:"goodsName,omitempty"`
	GoodsUnitAmount  *Amount `json:"goodsUnitAmount,omitempty"`
	GoodsQuantity    string  `json:"goodsQuantity,omitempty"`
	GoodsUrl         string  `json:"goodsUrl,omitempty"`
	GoodsCategory    string  `json:"goodsCategory,omitempty"`
}
