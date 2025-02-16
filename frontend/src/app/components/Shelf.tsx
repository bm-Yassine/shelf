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

    const [itemKinds, setItemKinds] = useState([{ Id: -1, Name: "null" }])

    const [selectedWishlistItem, setSelectedWishlistItem] = useState<number | null>(null);
    const [selectedOfferlistItem, setSelectedOfferlistItem] = useState<number | null>(null);



    const WhiteBox = "rounded-full border border-solid border-transparent transition-colors flex items-center justify-center bg-foreground text-background gap-2 hover:bg-[var(--c-100)] text-sm sm:text-base  h-10 sm:h-12 px-4 sm:px-5 sm:min-w-44"

    useEffect(() => {
        const fetchData = async () => {
            try{
            const response = await axios.get("http://localhost:8080/itemKinds",{})
            setItemKinds(response.data);
            } catch (error) {
                console.error("Error fetching data:", error);
                alert("An error occurred while fetching data.");
            }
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
    //id - id of item to add
    //list - 0 = wishlist / 1 = offerlist       other numbers are invalid
    function AddToShelf(id: number, list: number)
    {
        axios.post("http://localhost:8080/createItem", "owner=" + un +"&kindId=" + id + "&shelf=" + list,
                {
                headers: {
                  'Content-Type': 'application/x-www-form-urlencoded',
                }
            });
        setTimeout(RecheckShelf,100)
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

                    <div className="mt-4">
                        <h2 className="text-xl font-bold mb-2">ADD TO WISHLIST</h2>
                        <div className="flex gap-3 items-center">
                            <select
                                className="border-2 border-gray-400 rounded-lg px-3 py-2 bg-white text-black"
                                value={selectedWishlistItem || ""}
                                onChange={(e) => setSelectedWishlistItem(parseInt(e.target.value))}
                            >
                                <option value="" disabled>Select an item</option>
                                {itemKinds.map((a) => (
                                    <option key={a.Id} value={a.Id}>{a.Name}</option>
                                ))}
                            </select>
                            <button
                                onClick={() => selectedWishlistItem && AddToShelf(selectedWishlistItem, 0)}
                                className="border-2 border-gray-400 rounded-lg px-3 py-2 bg-white text-black shadow-md hover:bg-gray-200 transition"
                            >
                                Add
                            </button>
                        </div>
                    </div>

                    <div className="mt-4">
                        <h2 className="text-xl font-bold mb-2">ADD TO OFFERLIST</h2>
                        <div className="flex gap-3 items-center">
                            <select
                                className="border-2 border-gray-400 rounded-lg px-3 py-2 bg-white text-black"
                                value={selectedOfferlistItem || ""}
                                onChange={(e) => setSelectedOfferlistItem(parseInt(e.target.value))}
                            >
                                <option value="" disabled>Select an item</option>
                                {itemKinds.map((a) => (
                                    <option key={a.Id} value={a.Id}>{a.Name}</option>
                                ))}
                            </select>
                            <button
                                onClick={() => selectedOfferlistItem && AddToShelf(selectedOfferlistItem, 1)}
                                className="border-2 border-gray-400 rounded-lg px-3 py-2 bg-white text-black shadow-md hover:bg-gray-200 transition"
                            >
                                Add
                            </button>
                        </div>
                    </div>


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
