package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"
)

func SetRouter(r *ctx.FiberRouter) {
	db := db.DBConn
	_ = db

	//repositiry ---------------------------------------------------------------------------------------------------

	// core service ---------------------------------------------------------------------------------------------------

	// controller ---------------------------------------------------------------------------------------------------

	// router ------------------------------------------------------------------------------------------------
	backend := r.Group("/backend")
	api := backend.Group("/api")
	v1 := api.Group("/v1")

	_ = v1
}
