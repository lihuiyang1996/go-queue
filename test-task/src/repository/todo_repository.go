package repository

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/go-test-task/test-task/src/domain"
)

type mysqlRepository struct {
	database *sql.DB
}

func NewMysqlRepository(db *sql.DB) domain.TodoRepository {
	return &mysqlRepository{
		database: db,
	}
}

func (mr *mysqlRepository) Create(c context.Context, item *domain.TodoItem) (int64, error) {

	sqlStr := "INSERT INTO ToDoItem (description, due_date) VALUES (?, ?)"
	ret, err := mr.database.Exec(sqlStr, item.Description, item.DueDate)
	if err != nil {
		fmt.Printf("insert failed, err:%v\n", err)
		return 0, err
	}
	id, err := ret.LastInsertId()
	if err != nil {
		fmt.Printf("get lastinsert ID failed, err:%v\n", err)
		return 0, err
	}
	fmt.Printf("insert success, the id is %d.\n", id)
	return id, nil
}

func (mr *mysqlRepository) GetLatest(c context.Context) (*domain.TodoItem, error) {
	sqlStr := "SELECT id, description, due_date FROM ToDoItem ORDER BY id DESC LIMIT 1"

	row := mr.database.QueryRowContext(c, sqlStr)

	var item domain.TodoItem
	err := row.Scan(&item.ID, &item.Description, &item.DueDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no todo items found")
		}
		fmt.Printf("query failed, err: %v\n", err)
		return nil, err
	}

	return &item, nil
}
