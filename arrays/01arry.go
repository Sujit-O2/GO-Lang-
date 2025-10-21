package main
import 
"fmt"
func main(){
var auu [3]int32
auu[0]=10
auu[1]=20
auu[2]=39
fmt.Println(auu)
inaa:=[3]int32{1,23,3}
fmt.Print(inaa)
var suu [3]string
suu[0]="sujit"
suu[1]="jagan"
suu[2]="rudra"
fmt.Println(suu)
slicee :=[]int64{12,13,14,1,4}
fmt.Println("\n",slicee)
fmt.Println(len(slicee),cap(slicee))
slicee=append(slicee, 7,8,9)
fmt.Println("\n",slicee)
fmt.Println(len(slicee),cap(slicee))

}

