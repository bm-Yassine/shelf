import React from "react";
import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import axios from "axios";
import Cookies from "js-cookie";
import ShelfItem from "./ShelfItem";
import GridLayout from "react-grid-layout";

function Shelf() {
    //Checks if user is already logged in.
    const [un, setUn] = useState("null")
    const [ready, setReady] = useState(false)
    const [loggedin, setLoggedin] = useState(false)

    const [Wishlist, setWishlist] = useState([{Id: -1, Name: "null", KindTags: [{ Name: "Null" }] }])
    const [Offerlist, setOfferlist] = useState([{ Id: -1, Name: "null", KindTags: [{ Name: "Null" }] }])

    
    const [itemToAdd, setItemToAdd] = useState(-1);

    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] text-sm sm:text-base  h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"

    useEffect(() => {
        const fetchData = async () => {
            RecheckShelf()
            setReady(true);
        };
        fetchData(); // Call the function on component load
    }, []); // Empty dependency array ensures it only runs once on load
    function RecheckShelf()
    {
        axios.get("http://localhost:8080/auth",{withCredentials: true,})
        .then((response) => {
            if (response.data != "Cookie not found") {
                setLoggedin(true)
                setUn(response.data.substring(22))
                axios.get("http://localhost:8080/user/" + response.data.substring(22), {
                    withCredentials: true,
                }).then((response2) =>{setWishlist(response2.data.Wishlist);
                    setOfferlist(response2.data.Offerlist);});
            }
            else {
                setLoggedin(false)
            }
        })
        .catch((error) => {
        console.error("Error fetching data:", error);
        alert("An error occurred while fetching data.");
      });
    }

    //Inputs:
    //itemToAdd - the id of the itemKind to add. Idk how to get a list of itemKinds so for now just allow the user to type the id directly
    //list - 0 = wishlist / 1 = offerlist       other numbers are invalid
    function AddToShelf(list: number)
    {
        if(itemToAdd < 1 || list < 0 || list > 1)
        {
            alert("Invalid item parameters");
            return;
        }
        axios.post("http://localhost:8080/createItem", "owner=" + un +"&kindId=" + itemToAdd + "&shelf=" + list,
                {
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
            RecheckShelf()
    }

    if (ready) {
        if (loggedin) {
            return (
                <main>
                    <h1
                        style={{ fontSize: "4rem" }}>
                        <b>Your shelf :D</b>
                    </h1>

                    <h1>WISHLIST:</h1>
                    <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                        {Wishlist.map((a, index) => (
                            <div
                                key={index}
                                data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                            >
                                <ShelfItem id = {a.Id} name={a.Name} owner="" kindTags={a.KindTags} refresh={RecheckShelf}/>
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
                                <ShelfItem id = {a.Id} name={a.Name} owner="" kindTags={a.KindTags} refresh={RecheckShelf}/>
                            </div>
                        ))}
                    </GridLayout>
                    
                </main>
            );
        }
        else {
            return (
                <h1
                    style={{ fontSize: "10rem" }}>
                    <b>You are not logged in - error</b>
                </h1>
            
            )
        }
    }
};

export default Shelf;
