package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Course struct {
	CourseId    string `json:"courseid"`
	CourseName  string `json:"name"`
	CoursePrice int    `json:"price"`
	Author      *Author
}

type Author struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

var courses []Course

func (c *Course) isEmpty() bool {
	return c.CourseName == ""
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(`<h1>Wecome to my golang</h1>`))
}

func getAllCourses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(courses)
}

func getOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	courseId := params["id"]

	for _, val := range courses {
		if val.CourseId == courseId {
			json.NewEncoder(w).Encode(val)
			return
		}
	}
	json.NewEncoder(w).Encode("No course found")
	return

}

func createOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Body == nil {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	var course Course
	json.NewDecoder(r.Body).Decode(&course)
	if course.isEmpty() {
		json.NewEncoder(w).Encode("Please send some data")
		return
	}

	course.CourseId = strconv.Itoa(rand.Intn(100))
	courses = append(courses, course)
	json.NewEncoder(w).Encode(course)

}

func updateOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	courseId := params["id"]

	for index, val := range courses {
		if val.CourseId == courseId {
			courses = append(courses[:index], courses[index+1:]...)
			var course Course
			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = courseId
			courses = append(courses, course)
			json.NewEncoder(w).Encode(course)
		}
	}
	json.NewEncoder(w).Encode("No courseid found")
}

func deleteOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	courseId := params["id"]

	for index, val := range courses {
		if val.CourseId == courseId {
			courses = append(courses[:index], courses[index+1:]...)
			break
		}
	}
	json.NewEncoder(w).Encode("Course Deleted...")
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/", serveHome).Methods(http.MethodGet)
	r.HandleFunc("/courses", getAllCourses).Methods(http.MethodGet)
	r.HandleFunc("/course/{id}", getOneCourse).Methods(http.MethodGet)
	r.HandleFunc("/course", createOneCourse).Methods(http.MethodPost)
	r.HandleFunc("/course/{id}", updateOneCourse).Methods(http.MethodPut)
	r.HandleFunc("/course/{id}", deleteOneCourse).Methods(http.MethodDelete)

	log.Fatal(http.ListenAndServe("9090", r))
}
