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
    const WhiteBox = "bg-[var(--c-100)] rounded-2xl flex justify-between border-4 border-solid border-foreground text-background gap-2 text-sm sm:text-base w-full h-full px-4 sm:px-5";
    const TextColor = "text-background"
    return(
        <div className= {WhiteBox}>
          <div>
            <b style={{ fontSize: "1.5rem" }} className = {TextColor}>{props.name}</b>
            <ul>
              {props.kindTags.map((a, index) => (
                <li key={index} className = {TextColor}>{a.Name}</li>
              ))}
            </ul>
          </div>
          {props.owner != "" ? 
          (<div>
            <ul><b className = {TextColor}>Owner:</b></ul>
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