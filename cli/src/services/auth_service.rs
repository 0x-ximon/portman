use std::env;

use anyhow::{anyhow, Ok, Result};
use serde::Deserialize;

use crate::{
    configs::API_URL, contracts::portman_account::PortmanAccount::PortmanAccountCalls::initialize,
    meta::User,
};

#[derive(Deserialize, Debug)]
struct InitiateResponse {
    session: String,
    url: String,
    otp: String,
}

#[derive(Debug)]
pub struct AuthService {}

impl AuthService {
    pub fn new() -> Self {
        Self {}
    }

    fn initiate(self: &Self) -> Result<InitiateResponse> {
        let api_url = env::var("API_URL").unwrap_or(API_URL.to_string());
        let body = reqwest::blocking::get(api_url + "/auth/initiate")?.text()?;

        let response = serde_json::from_str::<InitiateResponse>(&body)?;
        Ok(response)
    }

    pub fn register(self: &Self) -> Result<User> {
        Err(anyhow!("Unimplemented"))
    }

    pub fn authenticate(self: &Self) -> Result<User> {
        let initialize_response = self.initiate()?;

        if webbrowser::open(&initialize_response.url).is_ok() {
            Ok(User {})
        } else {
            Err(anyhow!("Failed to open web browser for authentication"))
        }
    }
}
