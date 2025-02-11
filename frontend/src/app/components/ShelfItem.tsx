import React from "react";
import { Link } from "react-router-dom";
interface ItemProps {
    id: number;
    name: string;
    owner: string;
    kindTags: { Name: string }[];
}

//TODO make the item a button that redirects to its entry in the database.
function ShelfItem(props: ItemProps) {
    const WhiteBox = "bg-[var(--c-100)] rounded-2xl flex justify-between border-4 border-solid border-foreground gap-2 text-sm sm:text-base w-full h-full px-4 sm:px-5";
    const TextColor = "text-[var(--searchtext)]"
    return (
        <div className={WhiteBox}>
            <div>
                <b style={{ fontSize: "1.5rem" }} className={TextColor}>{props.name}</b>
                <ul>
                    {props.kindTags.map((a, index) => (
                        <li key={index} className={TextColor}>{a.Name}</li>
                    ))}
                </ul>
                <button> ADD TAG </button>
            </div>
            <div>
                <button> REMOVE ITEM </button>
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