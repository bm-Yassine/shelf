import React from "react";
import { useEffect} from "react";
import axios from "axios";

function Tests() {
    useEffect(() => {
        const fetchData = async () => {
          try {
            const response = await axios
            .post("http://localhost:8080/acceptTrade", "tradeId=" + 1 + "&userId=" + 1,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("AcceptTrade Test\n\n" + response.data);

            const response4 = await axios
            .post("http://localhost:8080/unacceptTrade", "tradeId=" + 1 + "&userId=" + 1,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("UnacceptTrade Test\n\n" + response4.data);

            const response2 = await axios
            .post("http://localhost:8080/addItemToTrade", "tradeId=" + 1 + "&userId=" + 1 + "&itemId=" + 5,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("AddItemToTrade Test\n\n" + response2.data);
            /*
            const response7 = await axios
            .post("http://localhost:8080/removeItemFromTrade", "tradeId=" + 1 + "&userId=" + 1 + "&itemId=" + 5,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("RemoveItemFromTrade Test\n\n" + response7.data);
            */

            const response5 = await axios.get("http://localhost:8080/trades/Pararos" , {
            });
            alert("TradeHistory Test\n\n" + JSON.stringify(response5.data));
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
          
          const response6 = await axios
            .post("http://localhost:8080/beginTrade", "user1=Pararos&user2=TheRetard" ,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("BeginTrade Test\n\n" + response6.data);

            const response7 = await axios.get("http://localhost:8080/trade/1", {
            });

            alert("GetTrade Test\n\n" + JSON.stringify(response7.data));
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
    
    return (
          <main>
          </main>
    );
};

export default Tests;