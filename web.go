
package main
import ("encoding/json";"fmt";"net/http")
const PORT=15840
func handler() http.Handler {
 mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","text/html; charset=utf-8"); fmt.Fprint(w,PAGE) })
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); fmt.Fprintf(w,`{"ok":true,"agente":"ara1584","porta":%d}`,PORT) })
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(analyze(demoBookings())) })
 mux.HandleFunc("/api/review",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST" { http.Error(w,"method",405); return }
  var wrap struct{Bookings []Booking `json:"bookings"`}
  if err:=json.NewDecoder(r.Body).Decode(&wrap);err!=nil{ http.Error(w,err.Error(),400); return }
  w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(analyze(wrap.Bookings)) })
 return mux }
func serve() { fmt.Printf("ARA 1584 at http://127.0.0.1:%d\n",PORT); http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d",PORT),handler()) }
