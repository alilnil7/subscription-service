package repository
import (
    "database/sql"
    "fmt"
    "strings" 
    "subscription-service/internal/model"
)
type SubscriptionRepo struct {
    DB *sql.DB
}

func NewSubscriptionRepo(db *sql.DB) *SubscriptionRepo {
    return &SubscriptionRepo{DB: db}
}

func (r *SubscriptionRepo) Create(s model.Subscription) error {
    _, err := r.DB.Exec(`INSERT INTO subscriptions 
    (service_name, price, user_id, start_date, end_date) 
    VALUES ($1, $2, $3, $4, $5)`,
    s.ServiceName, s.Price, s.UserID, formatDate(s.StartDate), s.EndDate,
    )

    return err
}
func formatDate(ym string) string {
    // ym в виде "07-2025"
    parts := strings.Split(ym, "-")
    if len(parts) != 2 {
        return "1970-01-01" // на случай ошибки
    }
    month := parts[0]
    year := parts[1]
    return fmt.Sprintf("%s-%s-01", year, month) // YYYY-MM-DD
}

func (r *SubscriptionRepo) GetAll() ([]model.Subscription, error) {
    rows, err := r.DB.Query("SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var subs []model.Subscription
    for rows.Next() {
        var s model.Subscription
        var endDate sql.NullString
        if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &endDate); err != nil {
            return nil, err
        }
        if endDate.Valid {
            s.EndDate = &endDate.String
        }
        subs = append(subs, s)
    }
    return subs, nil
}

func (r *SubscriptionRepo) GetTotalPrice(userID, serviceName, start, end string) (int, error) {
    query := `SELECT SUM(price) FROM subscriptions WHERE 1=1`
    args := []interface{}{}
    i := 1

    if userID != "" {
        query += fmt.Sprintf(" AND user_id = $%d", i)
        args = append(args, userID)
        i++
    }
    if serviceName != "" {
        query += fmt.Sprintf(" AND service_name = $%d", i)
        args = append(args, serviceName)
        i++
    }
    if start != "" {
        query += fmt.Sprintf(" AND start_date >= $%d", i)
        args = append(args, start+"-01")
        i++
    }
    if end != "" {
        query += fmt.Sprintf(" AND start_date <= $%d", i)
        args = append(args, end+"-01")
        i++
    }

    var total sql.NullInt64
    err := r.DB.QueryRow(query, args...).Scan(&total)
    if err != nil {
        return 0, err
    }
    if total.Valid {
        return int(total.Int64), nil
    }
    return 0, nil
}
