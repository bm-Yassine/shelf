import React from "react";
import { Link, useNavigate} from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Item from "./Item";
import GridLayout from "react-grid-layout";
import TradeInfoBox from "./TradeInfoBox";

function User() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)
    const [userFound,setUserFound] = useState(true)
    const [Wishlist,setWishlist] = useState([{Name: "null", KindTags: [{Name: "Null"}]}])
    const [Offerlist,setOfferlist] = useState([{Name: "null", KindTags: [{Name: "Null"}]}])
    const [Trades, setTrades] = useState([{
                                          Id: -1, 
                                          User1: 
                                            {
                                              Id: -1, 
                                              Name: "null", 
                                              Accepted: false, 
                                              Items: 
                                                [{
                                                    Id: -1, 
                                                    KindId: -1, 
                                                    OwnerId: -1, 
                                                    Shelf: 0,
                                                    Name: "null",
                                                    OwnerName: "null",
                                                    KindTags:
                                                    [{
                                                      Id: -1,
                                                      Name: "null"
                                                    }]
                                                }]
                                              },
                                          User2: 
                                            {
                                              Id: -1, 
                                              Name: "null", 
                                              Accepted: false, 
                                              Items: 
                                                [{
                                                    Id: -1, 
                                                    KindId: -1, 
                                                    OwnerId: -1, 
                                                    Shelf: 0,
                                                    Name: "null",
                                                    OwnerName: "null",
                                                    KindTags:
                                                    [{
                                                      Id: -1,
                                                      Name: "null"
                                                    }]
                                                }]
                                              }
                                          }])

    //Box look definition
    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] text-sm sm:text-base"
    const navigate = useNavigate(); 
    //Runs on load
    useEffect(() => {
        const fetchData = async () => {
            //Check if user is logged in
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
            });
            setUn(response.data); // Save the response data
          
         
            
            const response2 = await axios.get("http://localhost:8080/user/" + window.location.hash.substring(7) , {});
            if(JSON.stringify(response2.data).substring(0,7) == "no user")
            {
              setUserFound(false);
            }
            else
            {
              setWishlist(response2.data.Wishlist);
              setOfferlist(response2.data.Offerlist);
            }

            const response3 = await axios.get("http://localhost:8080/trades/" + window.location.hash.substring(7) , {
            });

            setTrades(response3.data);
          } 
          catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
          setReady(true);
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load
      
      function tradePressed()
      {
          var tradeFound = false;

          if(Trades != null)
          {
            Trades.forEach(function(a) {
                //Exists a trade between users
                if((a.User1.Name == un.substring(22) && a.User2.Name == window.location.hash.substring(7)) || (a.User1.Name == window.location.hash.substring(7)) && a.User2.Name == un.substring(22))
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
            axios.post("http://localhost:8080/beginTrade", "user1=" + un.substring(22) + "&user2=" + window.location.hash.substring(7),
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
        if(userFound)
        {
            return (
                <main>
                  <b style={{ fontSize: "3rem" }}>{window.location.hash.substring(7)}</b>
                  <h1>WISHLIST:</h1>
                  <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                  {Wishlist.map((a, index) => (
                      <div
                      key={index}
                      data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                      >
                      <Item name={a.Name} owner="" kindTags={a.KindTags} />
                      </div>
                  ))}
                  </GridLayout>
      
                  <h1>OFFERLIST:</h1>
                  <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                  {Offerlist.map((a, index) => (
                      <div
                      key={index}
                      data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                      >
                      <Item name={a.Name} owner="" kindTags={a.KindTags} />
                      </div>
                  ))}
                  </GridLayout>
      
                  {un == "Cookie not found" ? "You need to log in to trade." 
                  : un.substring(22) == window.location.hash.substring(7) ? "You cannot trade with yourself" 
                  : <button 
                  className={WhiteBox + 
                    "h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"}
                    onClick={tradePressed}>
                  Trade
                  </button>}
      
                  <h1>TRADE HISTORY:</h1>
                  {Trades != null ? 
                    <GridLayout className="layout" cols={3} rowHeight={150} width={1200}>
                    {Trades.map((a, index) => (
                        <div
                        key={index}
                        data-grid={{ x: index % 3, y: Math.floor(index/3), w: 1, h: 1, static: true }}
                        >
                        <TradeInfoBox id={a.Id} user1={a.User1.Name} user2={a.User2.Name} accept1={a.User1.Accepted} accept2={a.User2.Accepted} itemcnt1={a.User1.Items.length} itemcnt2={a.User2.Items.length}/>
                        </div>
                    ))}
                    </GridLayout>
                    : "No trades yet"
                  }
                </main>
          );
        }
        else
        {
            return (
                <div className="grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20 font-[family-name:var(--font-geist-sans)]">
                    <main className="flex flex-col gap-2 row-start-2 sm:items-center">
                        <b style={{ fontSize: "4rem" }}>404 User not found</b>
                    </main>
                </div>
            );
        }
    } 
};

export default User;