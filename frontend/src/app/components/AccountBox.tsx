import React from "react";
import { Link , useNavigate} from "react-router-dom";
import { useState, useEffect } from "react";
import axios from "axios";
import Cookies from "js-cookie";
//TODO make the item a button that redirects to its entry in the database.
function AccountBox()
{
    const WhiteBox = "bg-[var(--c-100)] rounded-2xl flex justify-between border-4 border-solid border-foreground gap-2 text-sm sm:text-base w-full h-full px-4 sm:px-5";
    const TextColor = "text-[var(--searchtext)] hover:text-background transition-colors"
    const navigate = useNavigate();
    const [open, setOpen] = useState(false);
    const [un, setUn] = useState("null");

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
          } catch (error) {
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
    

    function AccountPressed()
    {
        var reload = window.location.hash.substring(0,6) == "#/user"
        axios
        .get("http://localhost:8080/auth",{
          withCredentials: true,
        })
        .then((response) => {
          if(response.data == "Cookie not found")
          {
            alert("You need to log in first.");
            navigate("/login");
          }
          else
          {
            navigate("/user/" + response.data.substring(22));
            if(reload){navigate(0)}
          }
        })
        .catch((error) => {
          console.error("Error fetching data:", error);
        });
    }
    function LogOut()
    {
      Cookies.remove('login');
      Cookies.remove('password');
      navigate("/");
      window.location.reload();
    }

    if(open)
    {
        return(
            <div className= {WhiteBox}>
                <button className={TextColor} onClick={()=>{setOpen(false)}}>{"=>"}</button>
                <button className={TextColor} onClick={AccountPressed}>Profile</button>
                <Link className= {TextColor} to="/shelf">Shelf</Link>
                <button className={TextColor} onClick={LogOut}>Log Out</button>
            </div>
        )
    }
    else
    {
        return(
            <div className= {WhiteBox}>
                <button className={TextColor} onClick={()=>{setOpen(true)}}>
                    <b>{"<= " + un.substring(22)}</b>
                </button>
            </div>
        )
    }
}

export default AccountBox;