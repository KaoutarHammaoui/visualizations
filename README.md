VISUALIZATIONS

A web application built with **Go** that consumes and visualizes data from the **Groupie Trackers API**. The application presents information about artists and bands through an interactive and user-friendly interface, allowing users to explore their history, members, concert locations, and tour dates.

## ✨ Features

* 🎤 Browse artists and bands
* 📅 View first album release dates
* 👥 Display band members
* 📍 Explore past and upcoming concert locations
* 🗓️ View concert dates
* 🔗 Connect artists, locations, and dates through API relationships
* ⚡ Dynamic client-server interactions
* 🚨 Graceful error handling for invalid routes and server errors

## 🛠️ Tech Stack

* **Backend:** Go
* **Frontend:** HTML, CSS, JavaScript
* **Data Source:** Groupie Trackers REST API
* **Architecture:** Client–Server

## 📁 Project Structure

```text
visualizations/
├── handlers/
├── web/
├── go.mod
└── main.go
```

## 🚀 Getting Started

### Clone the repository

```bash
git clone https://github.com/KaoutarHammaoui/visualizations.git
cd visualizations
```

### Run the application

```bash
go run .
```

Open your browser and visit:

```text
http://localhost:8080
```

## 📡 API

The application retrieves and combines data from the Groupie Trackers API, including:

* Artists
* Concert locations
* Concert dates
* Artist-location-date relationships

This data is processed on the server and displayed through an intuitive web interface.

## 📸 Screenshots
<img width="1366" height="768" alt="image" src="https://github.com/user-attachments/assets/134cbabd-e074-4c10-ab2c-e8bec2048292" />
<img width="1366" height="768" alt="image" src="https://github.com/user-attachments/assets/1ff3f24c-0891-476a-9cd0-57ba9730e2c4" />


## 🤝 Contributors

* Kaoutar Hammaoui — https://github.com/KaoutarHammaoui

* Oumaima Talhaoui — https://github.com/oumaimatlh
  
* Baha-eddine aboul ouafa — https://github.com/bahaeAether

## 📄 License

This project was developed for educational purposes to practice working with APIs, JSON data, Go web development, and client-server communication.
