package order

import (
	"fmt"
	"time"

	"github.com/parthavpovil/delivery-system/internals/db"
	"github.com/parthavpovil/delivery-system/internals/models"
	"github.com/parthavpovil/delivery-system/internals/service"
)

var states =[]string{"processing", "dispactched", "in_transit", "delivered"}

func StartOrderTrack(orderId uint){
	go func(){
		for _,s:=range states{

			time.Sleep(10*time.Second)

			var order models.Order

			db.DB.First(&order,orderId)

			if order.Cancelled{
				fmt.Printf("order %d cancelled stoppoed tracking",orderId)
				red:=fmt.Sprintf("order:%d:status", orderId)
				is:=fmt.Sprintf("%d|%s",order.CustomerID,"cancelled")
				db.Redis.Set(db.Ctx,red,is,0)

				fmt.Printf("Sending cancellation email for order %d\n", orderId)
                go service.SendStatusUpdate(orderId, order.CustomerID, "cancelled")
				return
			}

			order.Status=s
			db.DB.Save(&order)

			red:=fmt.Sprintf("order:%d:status", orderId)
			is:=fmt.Sprintf("%d|%s",order.CustomerID,s)
			db.Redis.Set(db.Ctx,red,is,0)

			fmt.Printf(" Order %d updated to status: %s\n", orderId, s)

			fmt.Printf(" Calling email service for order %d, customer %d, status %s\n", orderId, order.CustomerID, s)
			go service.SendStatusUpdate(orderId,order.CustomerID,s)


		}
	}()
}

