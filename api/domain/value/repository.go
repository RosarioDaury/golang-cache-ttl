package value

import (
	"errors"
	"inmemorycache/database"
	"inmemorycache/utils/cache"
	"log"
)

func InsertValue(name string, value string) (Value, error) {
	db := database.GetDB()
	if db == nil {
		return Value{}, errors.New("database not connected")
	}
	query := "INSERT INTO values_table (name, value) VALUES (?, ?)"
	result, err := db.Exec(query, name, value)
	if err != nil {
		return Value{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Value{}, err
	}

	query = "SELECT * FROM values_table WHERE id = ?"
	rows, err := db.Query(query, id)
	if err != nil {
		return Value{}, err
	}
	defer rows.Close()

	var data Value
	for rows.Next() {
		err := rows.Scan(&data.Id, &data.Name, &data.Value, &data.CreatedAt, &data.UpdatedAt)
		if err != nil {
			return Value{}, err
		}
	}

	cacheData := cache.Cache{
		Id:        data.Id,
		Key:       data.Name,
		Val:       data.Value,
		CreatedAt: data.CreatedAt,
		UpdatedAt: data.UpdatedAt,
	}
	_ = cache.SetCache(cacheData, 60) // 60 seconds

	log.Println("InsertValue: data inserted", data)
	return data, nil
}

func GetValues() ([]Value, error) {
	db := database.GetDB()
	if db == nil {
		return []Value{}, errors.New("database not connected")
	}
	log.Println("GetValues: Querying values")
	query := "SELECT * FROM values_table"
	rows, err := db.Query(query)
	if err != nil {
		return []Value{}, err
	}
	var dataList []Value
	for rows.Next() {
		var data Value
		err := rows.Scan(&data.Id, &data.Name, &data.Value, &data.CreatedAt, &data.UpdatedAt)
		if err != nil {
			return []Value{}, err
		}
		dataList = append(dataList, data)
	}
	return dataList, nil
}

func GetValueByName(name string) (Value, error) {
	if c, err := cache.GetCache(name); err == nil {
		log.Println("GetValueByName: cache hit for", name)
		return Value{Id: c.Id, Name: c.Key, Value: c.Val, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}, nil
	}

	db := database.GetDB()
	if db == nil {
		return Value{}, errors.New("database not connected")
	}
	query := "SELECT * FROM values_table WHERE name = ?"
	rows, err := db.Query(query, name)
	if err != nil {
		return Value{}, err
	}
	defer rows.Close()

	var data Value
	for rows.Next() {
		err := rows.Scan(&data.Id, &data.Name, &data.Value, &data.CreatedAt, &data.UpdatedAt)
		if err != nil {
			return Value{}, err
		}
	}
	return data, nil
}

func DeleteValueByName(name string) error {
	if err := cache.DeleteCache(name); err != nil {
		log.Println("DeleteValueByName: error deleting cache", err)
	} else {
		log.Println("DeleteValueByName: cache deleted for", name)
	}

	db := database.GetDB()
	if db == nil {
		return errors.New("database not connected")
	}
	defer db.Close()
	query := "DELETE FROM values_table WHERE id = ?"
	_, err := db.Exec(query, name)
	if err != nil {
		return err
	}
	return nil
}
