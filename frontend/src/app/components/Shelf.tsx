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

    const [Wishlist, setWishlist] = useState([{ Name: "null", KindTags: [{ Name: "Null" }] }])
    const [Offerlist, setOfferlist] = useState([{ Name: "null", KindTags: [{ Name: "Null" }] }])

    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] text-sm sm:text-base  h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"

    useEffect(() => {
        const fetchData = async () => {
            try {
                const response = await axios.get("http://localhost:8080/auth", {
                    withCredentials: true,
                });
                if (response.data != "Cookie not found") {
                    setLoggedin(true)
                    setUn(response.data.substring(22))
                    const response2 = await axios.get("http://localhost:8080/user/" + response.data.substring(22), {
                        withCredentials: true,
                    });
                    setWishlist(response2.data.Wishlist);
                    setOfferlist(response2.data.Offerlist);
                }
                else {
                    setLoggedin(false)

                }
                
                setReady(true);
            } catch (error) {
                console.error("Error fetching data:", error);
                alert("An error occurred while fetching data.");
            }
        };
        fetchData(); // Call the function on component load
    }, []); // Empty dependency array ensures it only runs once on load


    if (ready) {
        if (loggedin) {
            return (
                <main>
                    <h1
                        style={{ fontSize: "10rem" }}>
                        <b>Shelf Page</b>
                    </h1>
                    <h1
                        style={{ fontSize: "5rem" }}>
                        <b>This is <i>barely</i> functional.</b>
                    </h1>
                    <h1
                        style={{ fontSize: "2rem" }}>
                        <i>Have fun!</i>
                    </h1>

                    <h1>WISHLIST:</h1>
                    <GridLayout className="layout" cols={4} rowHeight={150} width={1200}>
                        {Wishlist.map((a, index) => (
                            <div
                                key={index}
                                data-grid={{ x: index % 4, y: Math.floor(index / 4), w: 1, h: 1, static: true }}
                            >
                                <ShelfItem name={a.Name} owner="" kindTags={a.KindTags} />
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
                                <ShelfItem name={a.Name} owner="" kindTags={a.KindTags} />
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
                    <b>You are not logged in</b>
                </h1>
            
            )
        }
    }
};

export default Shelf;