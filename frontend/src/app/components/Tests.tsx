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

            const response2 = await axios
            .post("http://localhost:8080/addItemToTrade", "tradeId=" + 1 + "&userId=" + 1 + "&itemId=" + 5,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("AddItemToTrade Test\n\n" + response2.data);

            const response3 = await axios
            .post("http://localhost:8080/createItem", "ownerId=" + 1 + "&itemKindId=" + 19 + "&shelf=" + 0,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("CreateItem Test\n\n" + response3.data);

            const response4 = await axios
            .post("http://localhost:8080/removeItem", "ownerId=" + 1 + "&itemId=" + 13,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            alert("RemoveItem Test\n\n" + response4.data);

            const response5 = await axios.get("http://localhost:8080/getTradeHistory/Pararos" , {
            });
            alert("GetTradeHistory Test\n\n" + JSON.stringify(response5.data));
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
    
    return (
          <main>
          </main>
    );
};

export default Tests;