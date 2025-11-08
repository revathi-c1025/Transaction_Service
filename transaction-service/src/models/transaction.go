
package models

type Transaction struct {
    ID        int     `json:"id"`
    AccountID int     `json:"account_id"`
    Amount    float64 `json:"amount"`
    Type      string  `json:"type"`
}
