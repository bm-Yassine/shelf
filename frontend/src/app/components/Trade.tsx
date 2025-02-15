import React from "react";
import { useEffect, useState } from "react";
import axios from "axios";

function Trade() {
    //Checks if user is already logged in.
    const [un,setUn] = useState("null")
    const [ready,setReady] = useState(false)
    const [Offerlist, setOfferlist] = useState([{ Id: -1, Name: "null", KindTags: [{ Name: "Null" }] }])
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
              setInterval(()=>RefreshTrade(), 100)
            setReady(true);
          } catch (error) {
            console.error("Error fetching data:", error);
            alert("An error occurred while fetching data.");
          }
        };
        fetchData(); // Call the function on component load
      }, []); // Empty dependency array ensures it only runs once on load

    function RefreshTrade()
    {
      axios.get("http://localhost:8080/trade/" + window.location.hash.substring(8), {})
      .then((response)=>{
        setTrade(response.data)
      });
      axios.get("http://localhost:8080/auth", {
        withCredentials: true,
      })
      .then((response) =>{
        if(response.data != "Cookie not found")
          {
        axios.get("http://localhost:8080/user/" + response.data.substring(22), {})
        .then((response2)=>{
          if(JSON.stringify(response2.data).substring(1,8) != "no user")
          {
            setOfferlist(response2.data.Offerlist)
          }
        });
      }});
    }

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
      axios.post("http://localhost:8080/acceptTrade", "tradeId=" + Trade.Id + "&userId=" + userId,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            }).then((response)=>{
              alert(response.data);
            });
    }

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
      axios.post("http://localhost:8080/unacceptTrade", "tradeId=" + Trade.Id + "&userId=" + userId,
                {
                withCredentials: true,
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            }).then((response)=>{
              alert(response.data);
            });
    }



    if(ready)
    {
    return (
          <main>
          <h1 
            style={{ fontSize: "10rem" }}>
            <b>{un}</b>
        </h1>
        <h1>Id: {Trade.Id}</h1>
        <h1>{Trade.User1.Name} {Trade.User2.Name}</h1>
        <h1>{Trade.User1.Accepted ? "Yes" : "No"} {Trade.User2.Accepted  ? "Yes" : "No"}</h1>
        <div>
          <button onClick={()=>{AcceptTrade(1)}}>Accept Trade for user 1 </button>
          <button onClick={()=>{AcceptTrade(2)}}>Accept Trade for user 2 </button>
          <button onClick={()=>{UnacceptTrade(1)}}>Unaccept Trade for user 1</button>
          <button onClick={()=>{UnacceptTrade(2)}}>Unaccept Trade for user 2</button>
        </div>
        <b>Offerlist:</b>
        <div>
          {Offerlist.filter(a => //This is just to display items in offerlist that aren't in trade.
            !Trade.User1.Items.some(item => item.Id === a.Id)
          ).map((key, id) => {
            return <h1 key={id}>{key.Name}</h1>;
          })}
        </div>
        <b>Items1:</b>
        <div>{Trade.User1.Items.map((a,index) => (
          <h1 key={index}>{index}: {a.Name}</h1>
        ))}</div>
        <b>Items2:</b>
        <div>{Trade.User2.Items.map((a,index) => (
          <h1 key={index}>{index}: {a.Name}</h1>
        ))}</div>
        </main>
    );
  }
};

export default Trade;