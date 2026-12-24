package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
)

func todo(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case "GET":

		w.Header().Set("Content-Type", "application/json")

		slc, n := readfile(w)
		if n == 1 {

			return
		}

		data, err := json.Marshal(slc)
		if err != nil {

			log.Println("Failed to encode the given JSON data.")
			errencode(w, http.StatusInternalServerError, mssg)
			return
		}
		fmt.Fprintln(w, string(data))

	case "POST":

		if r.Header.Get("Content-Type") != "application/json" {

			log.Println("Client Error: Failed to send valid media-type")
			errencode(w, http.StatusUnsupportedMediaType, "Please send a valid media-type along with appropriate Header")
			return
		}

		var f Field
		var t Temp

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		err := decoder.Decode(&t)

		if err != nil || t.Title == nil || t.Completed == nil {

			log.Println("Client error: Failed to provide the proper JSON data.")
			errencode(w, http.StatusBadRequest, "Invalid JSON. Please follow the following format:-\n*Example:- {\"Title\":\"non-empty string\",\"Completed\":bool}\n*Ensure both values are passed.\n*ID is assigned by us.")
			return
		}

		if strings.TrimSpace(*t.Title) == "" {

			log.Println("Client error: Failed to provide the proper JSON data.")
			errencode(w, http.StatusBadRequest, "Invalid Input. Title cannot be empty.")

			return

		}

		slc, n := readfile(w)
		if n == 1 {

			return
		}

		newid := rand.Intn(9000) + 1000

	restart:
		for _, val := range slc {

			if *val.ID == newid {

				newid = rand.Intn(9000) + 1000
				goto restart
			}
		}

		f.ID = &newid
		f.Title = t.Title
		f.Completed = t.Completed

		slc = append(slc, f)

		num := writefile(slc, w)
		if num == 1 {
			return
		}

		w.WriteHeader(http.StatusCreated)

	default:
		log.Println("Client Error: Invalid Method request")
		errencode(w, http.StatusMethodNotAllowed, "Please use a valid method")

	}

}

func todoid(w http.ResponseWriter, r *http.Request) {

	var index int

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {

		log.Println("Client Error: Failed to send a valid ID.")
		errencode(w, http.StatusBadRequest, "Requested todo does not exist. Please send a valid todo ID.(Numeric Only)")
		return
	}

	slc, n := readfile(w)
	if n == 1 {

		return
	}

	for i, val := range slc {

		if *val.ID == id {

			index = i

			goto exists
		}
	}

	log.Println("Client Error: Failed to send a valid ID.")
	errencode(w, http.StatusNotFound, "Requested todo does not exist. Please send a valid todo ID.")

	return

exists:

	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")

		slc1, n := readfile(w)
		if n == 1 {

			return
		}

		for _, val := range slc1 {

			if *val.ID == id {

				data, err := json.Marshal(val)
				if err != nil {

					log.Println("Failed to encode the given JSON data.")
					errencode(w, http.StatusInternalServerError, mssg)
					return
				}

				fmt.Fprintln(w, string(data))
			}
		}

	case "PUT":
		if r.Header.Get("Content-Type") != "application/json" {

			log.Println("Client Error: Failed to send valid media-type")
			errencode(w, http.StatusUnsupportedMediaType, "Please send a valid media-type along with appropriate Header")
			return
		}

		var t Temp

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		err := decoder.Decode(&t)

		if err != nil || t.Title == nil || t.Completed == nil {

			log.Println("Client Error: Failed to provide the proper JSON data.")
			errencode(w, http.StatusBadRequest, "Invalid JSON. Please follow the following format .\nExample:- {\"Title\":\"non-empty string\",\"Completed\":bool}")
			return
		}

		if strings.TrimSpace(*t.Title) == "" {

			log.Println("Client Error: Failed to provide the proper JSON data.")
			errencode(w, http.StatusBadRequest, "Invalid Input. Title cannot be empty.")
			return
		}

		s, n := readfile(w)
		if n == 1 {

			return
		}

		*s[index].Title = *t.Title
		*s[index].Completed = *t.Completed

		writefile(s, w)

	case "PATCH":
		if r.Header.Get("Content-Type") != "application/json" {

			log.Println("Client Error: Failed to send valid media-type")
			errencode(w, http.StatusUnsupportedMediaType, "Please send a valid media-type along with appropriate Header")
			return
		}

		var t Temp

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		err := decoder.Decode(&t)

		if err != nil || (t.Title == nil && t.Completed == nil) {

			log.Println("Client Error: Failed to provide the proper JSON data.")
			errencode(w, http.StatusBadRequest, "Invalid JSON. Please follow the following format .\nExample:- {\"Title\":\"non-empty string\",\"Completed\":bool}")
			return
		}

		s, n := readfile(w)
		if n == 1 {

			return
		}

		if t.Title != nil {

			if strings.TrimSpace(*t.Title) == "" {

				log.Println("Client Error: Failed to provide the proper JSON data.")
				errencode(w, http.StatusBadRequest, "Invalid Input. Title cannot be empty.")
				return
			}

			*s[index].Title = *t.Title
		}

		if t.Completed != nil {

			*s[index].Completed = *t.Completed
		}

		writefile(s, w)

	case "DELETE":
		data, n := readfile(w)
		if n == 1 {

			return
		}

		data = append(data[:index], data[index+1:]...)

		n = writefile(data, w)
		if n == 1 {

			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		log.Println("Client Error: Invalid Method request.")
		errencode(w, http.StatusMethodNotAllowed, "Please use a valid method.")

	}

}

func welcome(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "Welcome to to Todo Server!!\n")
}
