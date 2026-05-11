package value

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetValuesController(c *gin.Context) {
	log.Println("GetValuesController: Getting values")
	values, err := GetValues()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(values) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No values found"})
		return
	}

	c.JSON(http.StatusOK, values)
}

type ValueRequest struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func CreateValueController(c *gin.Context) {
	var valueRequest ValueRequest
	if err := c.ShouldBindJSON(&valueRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	insertedValue, err := InsertValue(valueRequest.Name, valueRequest.Value)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, insertedValue)
}

func GetValueByNameController(c *gin.Context) {
	name := c.Param("name")
	value, err := GetValueByName(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if value.Id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Value not found"})
		return
	}

	c.JSON(http.StatusOK, value)
}

func DeleteValueByNameController(c *gin.Context) {
	name := c.Param("name")
	err := DeleteValueByName(name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Value deleted successfully"})
}

func Routes() *gin.Engine {
	var router *gin.Engine = gin.Default()

	router.GET("/values", GetValuesController)
	router.POST("/values", CreateValueController)
	router.GET("/values/:name", GetValueByNameController)
	router.DELETE("/values/:name", DeleteValueByNameController)

	return router
}
