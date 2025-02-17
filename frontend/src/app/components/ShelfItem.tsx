import React from "react";
import { Link } from "react-router-dom";
import { useState } from "react";
import axios from "axios";
interface ItemProps {
    id: number;
    name: string;
    owner: string;
    kindTags: { Name: string }[];
    refresh: Function;
}

//TODO make the item a button that redirects to its entry in the database.
function ShelfItem(props: ItemProps) {

    function DeleteThis()
    {
        try{
        axios.post("http://localhost:8080/deleteItem", "itemId=" + props.id,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
        }
        catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
          setTimeout(props.refresh,100)
    }

    const WhiteBox = "bg-[var(--c-100)] rounded-2xl flex justify-between border-4 border-solid border-foreground gap-2 text-sm sm:text-base w-full h-full px-2 sm:px-3 py-1";
    const TextColor = "text-[var(--searchtext)]" 
    const RemoveButton = "text-foreground rounded-3xl border-2 border-solid border-foreground bg-[var(--notaccept)] px-1 py-1 transition-colors hover:border-background hover:text-background "
    return (
        <div className={WhiteBox}>
            <div>
                <b style={{ fontSize: "1.5rem" }} className={TextColor}>{props.name}</b>
                <ul>
                    {props.kindTags.map((a, index) => (
                        <li key={index} className={TextColor}>{a.Name}</li>
                    ))}
                </ul>
            </div>
            <div>
                <b><button style={{ fontSize: "1.5rem" }} className={RemoveButton} onClick={DeleteThis}> ― </button></b>
            </div>
        </div>
    )
}

ShelfItem.defaultProps = {
    id: -1,
    name: "",
    owner: "",
    kindTags: [],
}
export default ShelfItem;