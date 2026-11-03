#include <drogon/drogon.h>
#include "controllers/AdminController.h"
using namespace drogon;
#include <iostream>
using namespace std;
#include <cstdlib>

string getEnv(const char* key, const char* defaultVal) {
    const char* val = getenv(key);
    return val ? string(val) : string(defaultVal);
}

int main(){
    string goServiceUrl = getEnv("GO_SERVICE_URL", "http://localhost:8080");
    string portStr = getEnv("PORT", "8081");
    int port = stoi(portStr);

    cout << "[Refundly C++ Dashboard] Starting on port " << port << endl;
    cout << "[Refundly C++ Dashboard] Connecting to Go service at " << goServiceUrl << endl;

    app()
        .setLogPath("./")
        .setLogLevel(trantor::Logger::kInfo)
        .addListener("0.0.0.0", port)
        .setThreadNum(4)
        .run();

    return 0;
}

