import React from "react";

interface ItemProps {
    name: string;
    kindTags: {Name : string}[];
  }

//TODO make the item a button that redirects to its entry in the database.
function Item(props : ItemProps)
{
    const WhiteBox = "rounded-2xl border border-solid border-transparent bg-foreground text-background gap-2 text-sm sm:text-base w-full h-full px-4 sm:px-5";

    return(
        <div className= {WhiteBox}>
        <b style={{ fontSize: "1.5rem" }}>{props.name}</b>
        
        {props.kindTags != null ?
        (<ul>
        {props.kindTags.map((a, index) => (
          <li key={index}>{a.Name}</li>
        ))}
        </ul>):(<></>)
        }
        </div>
    )
}

Item.defaultProps = {
    kindTags: [],
}
export default Item;