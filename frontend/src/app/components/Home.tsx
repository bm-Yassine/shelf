import React from "react";
import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Cookies from "js-cookie";

function Home() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    useEffect(() => {
        const fetchData = async () => {
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
              });
            setUn(response.data); // Save the response data
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
    
    function LogOut()
    {
      Cookies.remove('login');
      Cookies.remove('password');
      window.location.reload();
    }

    if(un == "You are not logged in.")
    {
      return (
          <main>
          <h1 
              style={{ fontSize: "10rem" }}>
              <b>The Item Exchange</b>
          </h1>
          <h1 
              style={{ fontSize: "5rem" }}>
              <b>This is <i>barely</i> functional.</b>
          </h1>
          <h1 
              style={{ fontSize: "2rem" }}>
              <i>Have fun!</i>
          </h1>
          <h1>{un}</h1>
          <Link to="/login" className="rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[#383838] dark:hover:bg-[#ccc] text-sm sm:text-base h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44">
              Login
          </Link>
          </main>
      );
    }
    else
    {
      return (
        <main>
        <h1 
            style={{ fontSize: "10rem" }}>
            <b>The Item Exchange</b>
        </h1>
        <h1 
            style={{ fontSize: "5rem" }}>
            <b>This is <i>barely</i> functional.</b>
        </h1>
        <h1 
            style={{ fontSize: "2rem" }}>
            <i>Have fun!</i>
        </h1>
        <h1>{un}</h1>
        <button 
        onClick={LogOut}
        className="rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[#383838] dark:hover:bg-[#ccc] text-sm sm:text-base h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44">
          Log Out
        </button>
        </main>
      );
    }
};

export default Home;