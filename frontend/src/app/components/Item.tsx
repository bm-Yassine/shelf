import React from "react";
import { Link} from "react-router-dom";
interface ItemProps {
    name: string;
    owner: string;
    kindTags: {Name : string}[];
  }

//TODO make the item a button that redirects to its entry in the database.
function Item(props : ItemProps)
{
    const WhiteBox = "rounded-2xl flex justify-between border border-solid border-transparent bg-foreground text-background gap-2 text-sm sm:text-base w-full h-full px-4 sm:px-5";

    return(
        <div className= {WhiteBox}>
          <div>
            <b style={{ fontSize: "1.5rem" }}>{props.name}</b>
            <ul>
              {props.kindTags.map((a, index) => (
                <li key={index}>{a.Name}</li>
              ))}
            </ul>
          </div>
          {props.owner != "" ? 
          (<div>
            <ul><b>Owner:</b></ul>
            <Link 
            to={"/user/" + props.owner} 
            className="text-[var(--c-30)] dark:text-white hover:text-gray-50 dark:hover:text-gray-100 transition-colors">
              {props.owner}
            </Link>
          </div>):(<></>)}
        </div>
    )
}

Item.defaultProps = {
    name: "",
    owner: "",
    kindTags: [],
}
export default Item;