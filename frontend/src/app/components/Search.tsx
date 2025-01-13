import React from "react";
import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Item from "./Item";
import GridLayout from "react-grid-layout";

function Search() {
    //Checks if user is already logged in.
    const [ready,setReady] = useState(false)
    const [resultFound,setResultFound] = useState(true) //Change to false once searching is functional
    const [result,setResult] = useState([{Owner: "null",Item: {Id: 1, Name: "Null", KindTags: [{Name: "Null"}]}}])
    //Runs on load
    useEffect(() => {
        const fetchData = async () => {
            try {
                const response = await axios.get("http://localhost:8080/search", {
                    params: { name: window.location.hash.substring(9) },
                    withCredentials: true,
                    headers: {
                      'Content-Type': 'application/x-www-form-urlencoded',
                    },
                    });
                    setResult(response.data)
                    setResultFound(!(JSON.stringify(response.data, null, 2) == "[]"));
              } catch (error) {
                console.error("Error fetching data:", error);
                alert("An error occurred while fetching data.");
              }
            setReady(true);
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load

    

    if(ready)
    {
        if(resultFound)
        {
            return (
                <main>
                <b style={{ fontSize: "3rem" }}>Search results for: {window.location.hash.substring(9).replaceAll("%20"," ")}</b>
                <h1>Items Found:</h1>
                <GridLayout className="layout" cols={1} rowHeight={150} width={1200}>
                        {result.map((a, index) => (
                        <div
                        key={index}
                        data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                        >
                        <Item name={a.Item.Name} owner={a.Owner} kindTags={a.Item.KindTags} />
                        </div>
                    ))}
                </GridLayout>
                <h1>Users Found:</h1>
                </main>
          );
        }
        else
        {
            return (
                <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
                    <main className="flex flex-col gap-2 row-start-2 sm:items-center">
                        <b style={{ fontSize: "4rem" }}>Sorry, couldn't find anything.</b>
                    </main>
                </div>
            );
        }
    } 
};

export default Search;