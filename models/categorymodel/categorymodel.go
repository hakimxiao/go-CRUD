package categorymodel

import (
	"go-CRUD/config"
	"go-CRUD/entities"
)

func GetAll() []entities.Category {
	rows, err := config.DB.Query(`SELECT * FROM categories`)
	if err != nil{
		panic(err)
	}

	// Tutup rows
	defer rows.Close()

	var categories []entities.Category

	for rows.Next() {
		var category entities.Category
		// & : address
		if err := rows.Scan(&category.Id, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
			panic(err)
		}
		
		categories = append(categories, category)
	
	}

	return categories
}