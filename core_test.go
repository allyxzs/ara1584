
package main
import ("os";"strings";"testing")
func TestDemoCount(t *testing.T){ if analyze(demoBookings()).Count!=len(demoBookings()){t.Fatal("count")} }
func TestProviderFullRefund(t *testing.T){ r:=analyze([]Booking{{Label:"h",Kind:"hotel",Price:1000,Paid:1000,CancelledBy:"provider"}})
 if r.Stake!=1000{t.Fatalf("stake %v",r.Stake)} }
func TestCustomerTiers(t *testing.T){ cases:=map[int]float64{40:900,20:700,10:500,3:200}
 for d,want:=range cases{ r:=analyze([]Booking{{Label:"h",Price:1000,Paid:1000,DaysBefore:d,CancelledBy:"customer"}})
  if r.Stake!=want{t.Fatalf("days %d stake %v want %v",d,r.Stake,want)} } }
func TestIssuePartial(t *testing.T){ r:=analyze([]Booking{{Label:"t",Kind:"tour",Price:400,Paid:400,CancelledBy:"none",Issue:true}})
 if r.Stake!=60{t.Fatalf("stake %v",r.Stake)} }
func TestChartDeterministic(t *testing.T){ if chartSVG()!=chartSVG(){t.Fatal("chart")}; if !strings.Contains(chartSVG(),"#38bdf8"){t.Fatal("palette")} }
func TestTrilingualPage(t *testing.T){ for _,s:=range []string{`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage","ara1584-lang","not legal advice"}{ if !strings.Contains(PAGE,s){t.Fatal(s)} }
 for _,k:=range []string{"subtitle","disclaimer","analyze","total","stake"}{ if strings.Count(PAGE,`"`+k+`":`)!=3{t.Fatal(k)} } }
func TestReadmesLink(t *testing.T){ for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{ b,err:=os.ReadFile(f); if err!=nil{t.Fatal(err)}
  for _,o:=range []string{"README.md","README.pt-BR.md","README.es.md"}{ if !strings.Contains(string(b),o){t.Fatalf("%s missing %s",f,o)} } } }
