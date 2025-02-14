import React from "react";
import { useEffect, useState } from "react";
import axios from "axios";

function Trade() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)

    useEffect(() => {
        const fetchData = async () => {
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
              });
              if(response.data != "Cookie not found")
              {
              setUn(response.data); // Save the response data
              }
              else
              {
                setUn("You are not logged in.")
              }
            setReady(true);
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
    

    if(ready)
    {
    return (
          <main>
          <h1 
            style={{ fontSize: "10rem" }}>
            <b>The Trade Page</b>
        </h1>
        <h1>Id: {window.location.hash.substring(8)}</h1>
        </main>
    );
  }
};

export default Trade;