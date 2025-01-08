import React from "react";
import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Item from "./Item";
import GridLayout from "react-grid-layout";

function User() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)
    const [userFound,setUserFound] = useState(true) //Change to false once user check is implemented

    //FOR TESTING - Delete later
    const Wishlist =  [
    {
        "Name": "Nvidia RTX 4090",
        "KindTags": [
          {
            "Name": "GPU"
          },
          {
            "Name": "PC part"
          }
        ]
      }
  ]

  const Offerlist =  [
    {
      "Name": "Nvidia RTX 3050",
      "KindTags": [
        {
          "Name": "GPU"
        },
        {
          "Name": "PC part"
        }
      ]
    },
    {
      "Name": "AMD Ryzen 5800",
      "KindTags": [
        {
          "Name": "CPU"
        },
        {
          "Name": "PC part"
        }
      ]
    },
    {
      "Name": "Some bike 1",
      "KindTags": [
        {
          "Name": "Bike"
        }
      ]
    }
  ]

    //Box look definition
    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[#383838] dark:hover:bg-[#ccc] text-sm sm:text-base"
    
    //Runs on load
    useEffect(() => {
        const fetchData = async () => {
            //Check if user is logged in
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
              });
            setUn(response.data); // Save the response data
            setReady(true);
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
          //TODO Check if user even exists
          //TODO Get info about shelves and trades of the user we're looking at


        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
      function tradePressed()
      {
        alert("Trading not implemented yet");
      }

    if(ready)
    {
        if(userFound)
        {
            return (
                <main>
                  <b style={{ fontSize: "3rem" }}>{window.location.hash.substring(7)}</b>
                  <h1>WISHLIST:</h1>
                  <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                  {Wishlist.map((a, index) => (
                      <div
                      key={index}
                      data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                      >
                      <Item name={a.Name} kindTags={a.KindTags} />
                      </div>
                  ))}
                  </GridLayout>
      
                  <h1>OFFERLIST:</h1>
                  <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                  {Offerlist.map((a, index) => (
                      <div
                      key={index}
                      data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                      >
                      <Item name={a.Name} kindTags={a.KindTags} />
                      </div>
                  ))}
                  </GridLayout>
      
                  {un == "You are not logged in." ? "You need to log in to trade." 
                  : un.substring(22) == window.location.hash.substring(7) ? "You cannot trade with yourself" 
                  : <button 
                  className={WhiteBox + 
                    "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"}
                    onClick={tradePressed}>
                  Trade
                  </button>}
      
                  <h1>TRADE HISTORY - COMING SOON</h1>
                </main>
          );
        }
        else
        {
            return (
                <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
                    <main className="flex flex-col gap-2 row-start-2 sm:items-center">
                        <b style={{ fontSize: "4rem" }}>404 User not found</b>
                    </main>
                </div>
            );
        }
    } 
};

export default User;