import React from "react";
import { useEffect, useState } from "react";
import axios from "axios";

function Trade() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)
    //Contains the offerlist of the currently logged in user
    const [Offerlist, setOfferlist] = useState([{ Id: -1, Name: "null", KindTags: [{ Name: "Null" }] }])
    //Contains the wishlist of the other user
    const [Wishlist,setWishlist] = useState([{ Id: -1, Name: "null", KindTags: [{Name: "Null"}]}])
    //Contains info about trade
    const [Trade, setTrade] = useState({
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
                                              })


    useEffect(() => {
        const fetchData = async () => {
          try {
            const response = await axios.get("http://localhost:8080/auth", {
                withCredentials: true,
              });
              if(response.data != "Cookie not found")
              {
                setUn(response.data.substring(22)); // Save the response data
              }
              else
              {
                setUn("You are not logged in.")
              }
              RefreshTrade()
            setReady(true);
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load

    //Refreshes data automatically
    function RefreshTrade()
    {
      try
      {
        axios.get("http://localhost:8080/trade/" + window.location.hash.substring(8), {})
        .then((response)=>{
          setTrade(response.data)
          axios.get("http://localhost:8080/auth", {
            withCredentials: true,
          })
          .then((response2) =>{
            if(response2.data != "Cookie not found")
              {
            axios.get("http://localhost:8080/user/" + response2.data.substring(22), {})
            .then((response3)=>{
              if(JSON.stringify(response3.data).substring(1,8) != "no user")
              {
                setOfferlist(response3.data.Offerlist)
              }
            });
            var otherUser = response.data.User1.Name;
            if(response2.data.substring(22) == response.data.User1.Name)
            {
              otherUser = response.data.User2.Name;
            }
            axios.get("http://localhost:8080/user/" + otherUser, {})
            .then((response3)=>{
              if(JSON.stringify(response3.data).substring(1,8) != "no user")
              {
                setWishlist(response3.data.Wishlist)
              }
            });
          }});

        });
      }
      catch (error) {
        console.error("Error fetching data:", error);
        alert("An error occurred while fetching data.");
      }
    }
    
    //Accepts trade - user determines whether its user1 or user2 accepting
    function AcceptTrade(user: number)
    {
      var userId = -1;
      if(user == 1)
      {
        userId = Trade.User1.Id;
      }
      else if(user == 2)
      {
        userId = Trade.User2.Id;
      }
      else
      {
        alert("Invalid user number. Cannot accept trade");
      }
      try{
      axios.post("http://localhost:8080/acceptTrade", "tradeId=" + Trade.Id + "&userId=" + userId,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            }).then((response)=>{
              //alert(response.data);
            });
      }
      catch (error) {
        console.error("Error fetching data:", error);
        alert("An error occurred while fetching data.");
      }
      setTimeout(RefreshTrade,100)
    }
    //Unaccepts trade - user determines whether its user1 or user2 unaccepting
    function UnacceptTrade(user: number)
    {
      var userId = -1;
      if(user == 1)
      {
        userId = Trade.User1.Id;
      }
      else if(user == 2)
      {
        userId = Trade.User2.Id;
      }
      else
      {
        alert("Invalid user number. Cannot unaccept trade");
      }
      try{
        axios.post("http://localhost:8080/unacceptTrade", "tradeId=" + Trade.Id + "&userId=" + userId,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            }).then((response)=>{
              //alert(response.data);
            });
          }
      catch (error) {
        console.error("Error fetching data:", error);
        alert("An error occurred while fetching data.");
      }
      setTimeout(RefreshTrade,100)
    }
    //Adds item to trade, item is the id of the item to be added
    function AddItemToTrade(item: number)
    {
      var userId = -1;
      if(un == Trade.User1.Name)
      {
        userId = Trade.User1.Id
      }
      else if(un == Trade.User2.Name)
      {
        userId = Trade.User2.Id
      }
      else
      {
        alert("Invalid user")
        return;
      }
      try{
        axios.post("http://localhost:8080/addItemToTrade", "tradeId=" + Trade.Id + "&userId=" + userId + "&itemId=" + item,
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
      setTimeout(UnacceptTradeForBoth,100)
    }
    //Removes item from trade, item is the id of the item to be removed
    function RemoveItemFromTrade(item: number)
    {
      var userId = -1;
      if(un == Trade.User1.Name)
      {
        userId = Trade.User1.Id
      }
      else if(un == Trade.User2.Name)
      {
        userId = Trade.User2.Id
      }
      else
      {
        alert("Invalid user")
        return;
      }
      try{
      axios.post("http://localhost:8080/removeItemFromTrade", "tradeId=" + Trade.Id + "&userId=" + userId + "&itemId=" + item,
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
      setTimeout(UnacceptTradeForBoth,100)
    }

    function UnacceptTradeForBoth()
    {
      try{
        if(Trade.User1.Accepted)
        {
          axios.post("http://localhost:8080/unacceptTrade", "tradeId=" + Trade.Id + "&userId=" + Trade.User1.Id,
                  {
                  withCredentials: true,
                  headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                  }
              })
        }
        if(Trade.User2.Accepted)
        {
          axios.post("http://localhost:8080/unacceptTrade", "tradeId=" + Trade.Id + "&userId=" + Trade.User2.Id,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            })
          } 
      }
      catch (error) {
        console.error("Error fetching data:", error);
        alert("An error occurred while fetching data.");
      }
      setTimeout(RefreshTrade,100)
    }
    const AcceptedBox = "bg-[var(--accept)] rounded-2xl border-4 border-solid border-foreground sm:px-5 text-[var(--foreground)]";
    const NotacceptedBox = "bg-[var(--notaccept)] rounded-2xl border-4 border-solid border-foreground sm:px-5 text-[var(--foreground)]";
    
    if(ready)
    {
      if(Trade.User1.Accepted && Trade.User2.Accepted)
      {
        //Trade finished - just display the data
      return (
        <main style={{ textAlign: "center", padding: "20px" }}>
  {/* Nagłówek z komunikatem "TRADE FINISHED" */}
  <b className={AcceptedBox}>TRADE FINISHED</b>

  {/* Panele z przedmiotami użytkowników */}
  <div
    style={{
      display: "flex",
      justifyContent: "center",
      gap: "50px",
      marginTop: "30px",
    }}
  >
    {/* Panel User1 */}
    <div
      style={{
        width: "30%",
        padding: "20px",
        border: "1px solid #ccc",
        borderRadius: "10px",
        boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
      }}
    >
      <b style={{ fontSize: "1.2rem" }}>{Trade.User1.Name}</b>
      <div
        style={{
          marginTop: "15px",
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "center",
          gap: "10px",
        }}
      >
        {Trade.User1.Items.map((a, index) => (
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
    </div>

    {/* Panel User2 */}
    <div
      style={{
        width: "30%",
        padding: "20px",
        border: "1px solid #ccc",
        borderRadius: "10px",
        boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
      }}
    >
      <b style={{ fontSize: "1.2rem" }}>{Trade.User2.Name}</b>
      <div
        style={{
          marginTop: "15px",
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "center",
          gap: "10px",
        }}
      >
        {Trade.User2.Items.map((a, index) => (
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
    </div>
  </div>
</main>

      );
      }
      else
      {
      return (
        //Trade in progress - controlls
        <main style={{ textAlign: "center", padding: "20px" }}>
  {/* Offerlist - wyświetlana, jeśli jesteś uczestnikiem transakcji */}
  {(un === Trade.User1.Name || un === Trade.User2.Name) && (
    <div style={{ marginTop: "20px" }}>
      <b>Your Offerlist:</b>
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          flexWrap: "wrap",
          gap: "10px",
          marginTop: "10px",
        }}
      >
        {Offerlist.filter((a) =>
          un !== "You are not logged in."
            ? un === Trade.User1.Name
              ? !Trade.User1.Items.some((item) => item.Id === a.Id)
              : !Trade.User2.Items.some((item) => item.Id === a.Id)
            : false
        ).map((key, id) => (
          <button
            key={id}
            onClick={() => AddItemToTrade(key.Id)}
            style={{
              border: "2px solid black",
              padding: "5px",
              borderRadius: "10px",
              backgroundColor: "var(--searchtext)",
              boxShadow: "0 8px 20px rgba(0, 0, 0, 0.2)",
              transition: "box-shadow 0.3s",
              cursor: "pointer",
              color:"black",
            }}
            onMouseEnter={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 10px 25px rgba(0, 0, 0, 0.3)")
            }
            onMouseLeave={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 8px 20px rgba(0, 0, 0, 0.2)")
            }
          >
            {key.Name}
          </button>
        ))}
      </div>
    </div>
  )}

  {/* Kontener dla paneli użytkowników */}
  <div
    style={{
      display: "flex",
      justifyContent: "center",
      gap: "50px",
      marginTop: "30px",
    }}
  >
    {/* Panel dla User1 */}
    <div
      style={{
        width: "30%",
        padding: "20px",
        border: "1px solid #ccc",
        borderRadius: "10px",
        boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
        transition: "box-shadow 0.3s",
      }}
      onMouseEnter={(e) =>
        (e.currentTarget.style.boxShadow = "0 4px 8px rgba(0,0,0,0.2)")
      }
      onMouseLeave={(e) =>
        (e.currentTarget.style.boxShadow = "0 2px 4px rgba(0,0,0,0.1)")
      }
    >
      <b style={{ fontSize: "1.2rem" }}>{Trade.User1.Name}</b>
      <div>{Trade.User1.Accepted ? <b className= {AcceptedBox}>Accepted</b> : <b className= {NotacceptedBox}>Not Accepted</b>}</div>
      {/* Items ustawione od lewej do prawej, z zawijaniem */}
      <div
        style={{
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "center",
          gap: "10px",
          marginTop: "15px",
        }}
      >
        {Trade.User1.Items.map((a, index) => (
          <div
            key={index}
            style={{
              padding: "5px 10px",
              border: "1px solid #ccc",
              borderRadius: "10px",
              boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
              transition: "box-shadow 0.3s",
              cursor: un === Trade.User1.Name ? "pointer" : "default",
            }}
            onMouseEnter={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 4px 8px rgba(0,0,0,0.2)")
            }
            onMouseLeave={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 2px 4px rgba(0,0,0,0.1)")
            }
          >
            {un === Trade.User1.Name ? (
              <button
                onClick={() => RemoveItemFromTrade(a.Id)}
                style={{
                  border: "none",
                  background: "none",
                  cursor: "pointer",
                  fontSize: "inherit",
                }}
              >
                {a.Name}
              </button>
            ) : (
              a.Name
            )}
          </div>
        ))}
      </div>
        {/* Przyciski Accept/Unaccept dla User1 */}
        {un == Trade.User1.Name &&( 
            <div style={{ marginTop: "10px" }}>
            {Trade.User1.Accepted ? 
            <b>
              <button
              onClick={() => UnacceptTrade(1)}
              style={{
                backgroundColor: "var(--notaccept)",
                borderRadius: "10px",
                padding: "5px 10px",
                border: "none",
                cursor: "pointer",
              }}
              >
                Unaccept
              </button>
            </b>
            :
            <b>
              <button
              onClick={() => AcceptTrade(1)}
              style={{
                marginRight: "10px",
                backgroundColor: "var(--accept)",
                borderRadius: "10px",
                padding: "5px 10px",
                border: "none",
                cursor: "pointer",
              }}
              >
                Accept
              </button>
            </b>
            }
            <b>
              <button
              onClick={RefreshTrade}
              style={{
                backgroundColor: "var(--refresh)",
                borderRadius: "10px",
                border: "none",
                padding: "5px 10px",
                cursor: "pointer",
              }}
              >
                Refresh
              </button>
            </b>
          </div>)}
        </div>

    {/* Panel dla User2 */}
    <div
      style={{
        width: "30%",
        padding: "20px",
        border: "1px solid #ccc",
        borderRadius: "10px",
        boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
        transition: "box-shadow 0.3s",
      }}
      onMouseEnter={(e) =>
        (e.currentTarget.style.boxShadow = "0 4px 8px rgba(0,0,0,0.2)")
      }
      onMouseLeave={(e) =>
        (e.currentTarget.style.boxShadow = "0 2px 4px rgba(0,0,0,0.1)")
      }
    >
      <b style={{ fontSize: "1.2rem" }}>{Trade.User2.Name}</b>
      <div>{Trade.User2.Accepted ? <b className= {AcceptedBox}>Accepted</b> : <b className= {NotacceptedBox}>Not Accepted</b>}</div>
      {/* Items ustawione od lewej do prawej, z zawijaniem */}
      <div
        style={{
          display: "flex",
          flexWrap: "wrap",
          justifyContent: "center",
          gap: "10px",
          marginTop: "15px",
        }}
      >
        {Trade.User2.Items.map((a, index) => (
          <div
            key={index}
            style={{
              padding: "5px 10px",
              border: "1px solid #ccc",
              borderRadius: "10px",
              boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
              transition: "box-shadow 0.3s",
              cursor: un === Trade.User2.Name ? "pointer" : "default",
            }}
            onMouseEnter={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 4px 8px rgba(0,0,0,0.2)")
            }
            onMouseLeave={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 2px 4px rgba(0,0,0,0.1)")
            }
          >
            {un === Trade.User2.Name ? (
              <button
                onClick={() => RemoveItemFromTrade(a.Id)}
                style={{
                  border: "none",
                  background: "none",
                  cursor: "pointer",
                  fontSize: "inherit",
                }}
              >
                {a.Name}
              </button>
            ) : (
              a.Name
            )}
          </div>
        ))}
      </div>
      {/* Przyciski Accept/Unaccept dla User2 */}
      {un == Trade.User2.Name &&  ( 
          <div style={{ marginTop: "10px" }}>
          {Trade.User2.Accepted ? 
            <b>
              <button
              onClick={() => UnacceptTrade(2)}
              style={{
                backgroundColor: "var(--notaccept)",
                borderRadius: "10px",
                padding: "5px 10px",
                border: "none",
                cursor: "pointer",
              }}
              >
                Unaccept
              </button>
            </b>
          :
            <b>
              <button
              onClick={() => AcceptTrade(2)}
              style={{
                marginRight: "10px",
                backgroundColor: "var(--accept)",
                borderRadius: "10px",
                padding: "5px 10px",
                border: "none",
                cursor: "pointer",
              }}
              >
                Accept
              </button>
            </b>
            }
            <b>
              <button
              onClick={RefreshTrade}
              style={{
                backgroundColor: "var(--refresh)",
                borderRadius: "10px",
                border: "none",
                padding: "5px 10px",
                cursor: "pointer",
              }}
              >
                Refresh
              </button>
            </b>
          </div>)}
    </div>
  </div>
  {(un === Trade.User1.Name || un === Trade.User2.Name) && (<div style={{ marginTop: "20px" }}>
      <b>Their Wishlist:</b>
      <div
        style={{
          display: "flex",
          justifyContent: "center",
          flexWrap: "wrap",
          gap: "10px",
          marginTop: "10px",
        }}
      >
        {Wishlist.filter((a) =>
          un !== "You are not logged in."
            ? un === Trade.User1.Name
              ? !Trade.User1.Items.some((item) => item.Id === a.Id)
              : !Trade.User2.Items.some((item) => item.Id === a.Id)
            : false
        ).map((key, id) => (
          <h1
            key={id}
            style={{
              border: "2px solid black",
              padding: "5px",
              borderRadius: "10px",
              backgroundColor: "var(--searchtext)",
              boxShadow: "0 8px 20px rgba(0, 0, 0, 0.2)",
              transition: "box-shadow 0.3s",
              color:"black",
            }}
            onMouseEnter={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 10px 25px rgba(0, 0, 0, 0.3)")
            }
            onMouseLeave={(e) =>
              (e.currentTarget.style.boxShadow =
                "0 8px 20px rgba(0, 0, 0, 0.2)")
            }
          >
            {key.Name}
          </h1>
        ))}
      </div>
    </div>)}
  <h1>Trade id: {Trade.Id}</h1>
</main>
      );
    }
  }
};

export default Trade;
