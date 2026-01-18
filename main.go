package narrator

import (
	"github.com/gin-gonic/gin"
	"github.com/maneeshjohn/narrator/utils"
)

func main() {
	r := gin.Default()

	// Summary endpoint handler
	r.GET("/summary", func(c *gin.Context) {
		file, err := c.FormFile("epub")
		utils.HandleError(err)

		utils.ParseEpub(file)
	})
}
