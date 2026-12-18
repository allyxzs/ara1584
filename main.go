
package main
import ("fmt";"os")
func show(res Result,lang string){
 titles:=map[string]string{"en":"ARA 1584 — Tourism Consumer Guide (demo, 2026-12-18)","pt":"ARA 1584 — Tourism Consumer Guide (demonstração, 2026-12-18)","es":"ARA 1584 — Tourism Consumer Guide (demostración, 2026-12-18)"}
 t:=titles[lang]; if t==""{t=titles["en"]}; fmt.Println(t)
 for _,i:=range res.Items{ fmt.Printf("- %-28s %10.2f  stake %9.2f  %s  %v\n",i.Label,i.Amount,i.Value,i.Status,i.Notes) }
 fmt.Printf("%d items · total %.2f · stake %.2f · score %.1f%%\n",res.Count,res.Total,res.Stake,res.Score)
 fmt.Println("Educational planning only — not legal advice.") }
func main(){
 args:=os.Args[1:]; lang:="en"
 for i,a:=range args{ if a=="--lang"&&i+1<len(args){lang=args[i+1]} }
 cmd:="demo"; if len(args)>0{cmd=args[0]}
 switch cmd{
 case "--version","version": fmt.Println("ara1584 1.0.0")
 case "demo": show(analyze(demoBookings()),lang)
 case "review":
  if len(args)<2{fmt.Fprintln(os.Stderr,"usage: ara1584 review exemplo/bookings.json");os.Exit(2)}
  bs,err:=loadBookings(args[1]); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}; show(analyze(bs),lang)
 case "grafico":
  out:="assets/grafico.svg"; if len(args)>1{out=args[1]}
  if err:=os.WriteFile(out,[]byte(chartSVG()),0644);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
  fmt.Println("wrote",out)
 case "serve": serve()
 default: fmt.Fprintln(os.Stderr,"unknown command",cmd); os.Exit(2) } }
