import React from "react";
import { useEffect} from "react";
import axios from "axios";

function Tests() {
    useEffect(() => {
        const fetchData = async () => {
          try {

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