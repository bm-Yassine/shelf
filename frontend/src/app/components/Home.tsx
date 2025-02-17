import React from "react";
import { Link, useNavigate } from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Cookies from "js-cookie";

function Home() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)
    const [recomended, setRecomended] = useState([{Id: -1, Name: "null", Score: 0, Wishlist: [{Name: "Null"}]}])
    const navigate = useNavigate(); 

    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] text-sm sm:text-base  h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"
    const RecomendBox = "bg-[var(--c-100)] rounded flex justify-between border-4 border-solid border-foreground text-[var(--searchtext)] gap-2 text-sm sm:text-base w-full h-full px-2 sm:px-3 py-1 transition-colors hover:border-[var(--boxhover)]";
    useEffect(() => {
        const fetchData = async () => {
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
              });
              if(response.data != "Cookie not found")
              {
                setUn(response.data); // Save the response data
                const response2 = await axios.get("http://localhost:8080/matchUsers", {
                  withCredentials: true,
                });
                setRecomended(response2.data);
              }
              else
              {
                setUn("You are not logged in.")
              }
            setReady(true);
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

    async function tradePressed(username: string)
      {
          var tradeFound = false;
          const response3 = await axios.get("http://localhost:8080/trades/" + username , {
          });
          if(response3.data != null)
          {
          response3.data.forEach(function(a: {
            Id: number
            User1: 
              {
                Name: string, 
                Accepted: boolean, 
              }
            User2: 
              {
                Name: string, 
                Accepted: boolean, 
                }
              }) {
                //Exists a trade between users
                if((a.User1.Name == un.substring(22) && a.User2.Name == username) || (a.User1.Name == username) && a.User2.Name == un.substring(22))
                {
                  //Trade is still ongoing
                  if(!(a.User1.Accepted && a.User2.Accepted))
                  {
                    alert("Existing trade found")
                    navigate("/trade/" + a.Id);
                    tradeFound = true;
                    return;
                  }
                }
            });
          }

          if(!tradeFound)
          {
            alert("Starting new trade");
            //No ongoing trade between users
            axios.post("http://localhost:8080/beginTrade", "user1=" + un.substring(22) + "&user2=" + username,
                  {
                  withCredentials: true,
                  headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                  }
              })
              .then((response)=>{
                if(response.data.substring(0,19) == "Trade began with id")
                {
                  navigate("/trade/" + response.data.substring(20))
                }
                else
                {
                  alert("Cannot redirect to trade. Please check your trades on your profile.")
                }
              });
          }
      }

    if(ready)
    {
    return (
          <main>
          <h1 
            style={{ fontSize: "10rem" }}>
            <b>The Item Exchange</b>
        </h1>
        <h1 
            style={{ fontSize: "5rem" }}>
            <b>This is <i>finally</i> functional.</b>
        </h1>
        <h1 
            style={{ fontSize: "2rem" }}>
            <i>Have fun!</i>
        </h1>

        <h1>{un}</h1>
        {un == "You are not logged in." ? 
        (<Link to="/login"
            className= {WhiteBox}>
            Login
        </Link>) 
        :(<div><button 
          onClick={LogOut}
          className= {WhiteBox}>
          Log Out
        </button>
        {recomended.length > 0 ?
          <div>
            <b style={{ fontSize: "2rem" }}>Trades recomended for You:</b>
            {recomended.map((a,index) => (
              <button key={index} className={RecomendBox} onClick={()=>{tradePressed(a.Name)}}>
                <div className="flex gap-2 ">
                  <b style={{ fontSize: "1.2rem" }}>{a.Name}</b>
                  <h1>Compatible items: {a.Score}</h1>
                </div>
                <div className="flex gap-1">
                  <h1>Their wishlist:</h1>
                  {a.Wishlist.map((a, index) => (
                    <div
                      key={index}
                      style={{
                        padding: "5px 10px",
                        border: "1px solid #ccc",
                        borderRadius: "10px",
                        boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                      }}
                    >
                      {a.Name}
                    </div>
                  ))}
                </div>
              </button>
            ))}
          </div>
        : <div>
            <b style={{ fontSize: "2rem" }}>{"We couldn't find any trades to recommend ):"}</b>
            <h1>Try adding items to your shelf.</h1>
          </div>
        }
        </div>
      )
        }
          </main>
    );
  }
};

export default Home;