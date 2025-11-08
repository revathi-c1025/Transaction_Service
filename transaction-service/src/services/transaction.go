
package services

import (
    "database/sql"
    "transaction-service/src/models"
)

func CreateTransaction(db *sql.DB, tx models.Transaction) error {
    _, err := db.Exec("INSERT INTO transactions (account_id, amount, type) VALUES ($1, $2, $3)", tx.AccountID, tx.Amount, tx.Type)
    return err
}

func GetAllTransactions(db *sql.DB) ([]models.Transaction, error) {
    rows, err := db.Query("SELECT id, account_id, amount, type FROM transactions")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var txs []models.Transaction
    for rows.Next() {
        var tx models.Transaction
        rows.Scan(&tx.ID, &tx.AccountID, &tx.Amount, &tx.Type)
        txs = append(txs, tx)
    }
    return txs, nil
}
