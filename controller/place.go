package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/puttipongchut/go-web-service/model"
)

var places = []model.ChiangMaiPlaces {
	{ID: "1", Name: "พระบรมราชานุสาวรีย์สามกษัตริย์", Address: "ถ. พระปกเกล้า ตำบลศรีภูมิ อำเภอเมืองเชียงใหม่ เชียงใหม่ 50200", Rating: 4.3},
	{ID: "2", Name: "วัดเจดีย์หลวงวรวิหาร", Address: "103 ถ. พระปกเกล้า ตำบลศรีภูมิ อำเภอเมืองเชียงใหม่ เชียงใหม่ 50200", Rating: 4.7},
	{ID: "3", Name: "ประตูท่าแพ", Address: "ถ. ท่าแพ ตำบลช้างคลาน อำเภอเมืองเชียงใหม่ เชียงใหม่ 50200", Rating: 4.3},
}

func GetPlaces(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, places)
}

func PostPlace(c *gin.Context) {
	var newPlace model.ChiangMaiPlaces

	if err := c.BindJSON(&newPlace); err != nil {
		return
	}

	places = append(places, newPlace)
	c.IndentedJSON(http.StatusCreated, newPlace)
}

func DeletePlace(c *gin.Context) {
	id := c.Param("id")
	for index, a := range places {
        if a.ID == id {
			places = append(places[:index], places[index+1:]...)
            c.IndentedJSON(http.StatusOK, gin.H{"message": "sucessfully deleted", "place": a})
            return
        }
    }
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "place not found"})
}

func GetPlaceByID(c *gin.Context) {
	id := c.Param("id")

	for _, a := range places {
        if a.ID == id {
            c.IndentedJSON(http.StatusOK, a)
            return
        }
    }
    c.IndentedJSON(http.StatusNotFound, gin.H{"message": "place not found"})
}