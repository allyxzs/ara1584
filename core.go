
package main
import ("encoding/json";"math";"os")
type Booking struct{Label string `json:"label"`;Kind string `json:"kind"`;Price float64 `json:"price"`;Paid float64 `json:"paid"`;DaysBefore int `json:"days_before"`;CancelledBy string `json:"cancelled_by"`;Issue bool `json:"issue"`}
type Item struct{Label string `json:"label"`;Amount float64 `json:"amount"`;Value float64 `json:"value"`;Status string `json:"status"`;Notes []string `json:"notes"`}
type Result struct{Count int `json:"count"`;Total float64 `json:"total"`;Stake float64 `json:"stake"`;Score float64 `json:"score"`;Items []Item `json:"items"`}
func r2(v float64) float64 { return math.Round(v*100)/100 }
func refundRate(b Booking) float64 {
 if b.CancelledBy=="provider" { return 1 }
 if b.CancelledBy=="customer" {
  switch { case b.DaysBefore>=30: return 0.9; case b.DaysBefore>=15: return 0.7; case b.DaysBefore>=7: return 0.5; default: return 0.2 } }
 if b.Issue { return 0.15 }
 return 0 }
func analyze(bs []Booking) Result {
 res:=Result{Count:len(bs)}; clean:=0
 for _,b:=range bs {
  refund:=r2(math.Min(b.Paid, b.Paid*refundRate(b)))
  if b.Issue && b.CancelledBy=="none" { refund=r2(math.Min(b.Paid,0.15*b.Price)) }
  notes:=[]string{}
  if b.CancelledBy=="provider" { notes=append(notes,"provider_cancelled","keep_voucher_option") }
  if b.CancelledBy=="customer" && b.DaysBefore<7 { notes=append(notes,"late_cancellation") }
  if b.Issue { notes=append(notes,"service_issue") }
  if b.Paid<b.Price { notes=append(notes,"partial_payment") }
  status:="ok"; if refund>0 { status="claim" }; if b.Issue { status="document" }
  if len(notes)==0 { clean++ }
  res.Total+=b.Paid; res.Stake+=refund
  res.Items=append(res.Items,Item{b.Label,r2(b.Paid),refund,status,notes}) }
 res.Total=r2(res.Total); res.Stake=r2(res.Stake)
 if res.Count>0 { res.Score=r2(100*float64(clean)/float64(res.Count)) }
 return res }
func demoBookings() []Booking { var bs []Booking; _=json.Unmarshal([]byte("[{\"label\": \"Hotel Serra Azul\", \"kind\": \"hotel\", \"price\": 1800, \"paid\": 1800, \"days_before\": 20, \"cancelled_by\": \"provider\", \"issue\": false}, {\"label\": \"City tour package\", \"kind\": \"package\", \"price\": 2400, \"paid\": 1200, \"days_before\": 35, \"cancelled_by\": \"customer\", \"issue\": false}, {\"label\": \"Beach resort weekend\", \"kind\": \"hotel\", \"price\": 1500, \"paid\": 1500, \"days_before\": 5, \"cancelled_by\": \"customer\", \"issue\": false}, {\"label\": \"Boat excursion\", \"kind\": \"tour\", \"price\": 420, \"paid\": 420, \"days_before\": 0, \"cancelled_by\": \"none\", \"issue\": true}, {\"label\": \"Mountain lodge\", \"kind\": \"hotel\", \"price\": 960, \"paid\": 480, \"days_before\": 12, \"cancelled_by\": \"customer\", \"issue\": false}, {\"label\": \"Museum pass bundle\", \"kind\": \"tour\", \"price\": 300, \"paid\": 300, \"days_before\": 40, \"cancelled_by\": \"none\", \"issue\": false}]"),&bs); return bs }
func loadBookings(path string)([]Booking,error){ data,err:=os.ReadFile(path); if err!=nil{return nil,err}
 var wrap struct{Bookings []Booking `json:"bookings"`}; if err=json.Unmarshal(data,&wrap);err!=nil{return nil,err}; return wrap.Bookings,nil }
