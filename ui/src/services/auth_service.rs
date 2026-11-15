use anyhow::{anyhow, Result};

use crate::meta::User;

#[derive(Debug)]
pub struct AuthService {}

impl AuthService {
    pub fn new() -> Self {
        Self {}
    }

    pub fn initialize(self: &Self) -> Result<User> {
        Err(anyhow!("Unimplemented"))
    }
}
