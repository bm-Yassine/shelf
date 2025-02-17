import React from "react";
import { Link} from "react-router-dom";
interface TradeProps {
    id: number;
    user1: string;
    user2: string;
    accept1: boolean;
    accept2: boolean;
    itemcnt1: number;
    itemcnt2: number;
  }

function TradeInfoBox(props : TradeProps)
{
    const WhiteBox = "bg-[var(--c-100)] rounded-2xl flex flex-col justify-between border-4 border-solid border-foreground gap-2 text-sm sm:text-base w-full h-full px-2 sm:px-3 py-1 transition-colors hover:border-[var(--boxhover)]"
    const TextColor = "text-[var(--searchtext)] flex flex-row justify-between"
    const AcceptedBox = "bg-[var(--accept)] rounded-2xl border-4 border-solid border-foreground sm:px-5 text-[var(--foreground)]";
    const NotacceptedBox = "bg-[var(--notaccept)] rounded-2xl border-4 border-solid border-foreground sm:px-5 text-[var(--foreground)]";
    return(
        <Link to={"/trade/" + props.id}>
            <div className={WhiteBox}>
                <div className= {TextColor}>
                    <b style={{ fontSize: "1.5rem" }}>{props.user1}</b> 
                    <b style={{ fontSize: "1.5rem" }}>{props.user2}</b>
                </div>
                <div className= {TextColor}>
                    <div>{props.accept1 ? <b className= {AcceptedBox}>Accepted</b> : <b className= {NotacceptedBox}>Not Accepted</b>}</div>
                    <div>{props.accept2 ? <b className= {AcceptedBox}>Accepted</b> : <b className= {NotacceptedBox}>Not Accepted</b>}</div>
                </div>
                <div className= {TextColor}>
                    <h1>Items Offered: {props.itemcnt1} </h1>
                    <h1>Items Offered: {props.itemcnt2}</h1>
                </div>
            </div>
        </Link>
    )
}

TradeInfoBox.defaultProps = {
    id: -1,
    user1: "",
    user2: "",
    accept1: false,
    accept2: false,
    itemcnt1: 0,
    itemcnt2: 0,
}
export default TradeInfoBox;