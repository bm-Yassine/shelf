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

    //Runs on load
    useEffect(() => {
        const fetchData = async () => {
            //TODO get search results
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
                <b style={{ fontSize: "3rem" }}>{window.location.hash.substring(9)}</b>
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