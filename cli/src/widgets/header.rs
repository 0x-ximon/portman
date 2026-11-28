use ratatui::{
    buffer::Buffer,
    layout::{Constraint, Direction, Flex, Layout, Rect},
    style::{Style, Stylize},
    widgets::{Block, Borders, Padding, Paragraph, StatefulWidget, Widget},
};

use crate::{
    configs::APP_VERSION,
    meta::{Action, Route},
    state::State,
    widgets::router::Router,
};

#[derive(Debug)]
pub struct Header {
    router: Router,
}

impl Header {
    pub fn new() -> Self {
        Self {
            router: Router::new(),
        }
    }
}

impl StatefulWidget for &Header {
    type State = State;

    fn render(self, area: Rect, buffer: &mut Buffer, state: &mut Self::State) {
        let block = Block::new()
            .borders(Borders::BOTTOM)
            .padding(Padding::symmetric(2, 0))
            .border_style(Style::new().dark_gray());

        match state.route {
            Route::Auth => {
                let layout = Layout::default()
                    .direction(Direction::Horizontal)
                    .constraints(vec![Constraint::Percentage(20), Constraint::Percentage(20)])
                    .flex(Flex::SpaceBetween)
                    .split(block.inner(area));

                let text = format!("portman v{}", APP_VERSION);
                Paragraph::new(text)
                    .dark_gray()
                    .left_aligned()
                    .render(layout[0], buffer);

                let hovered = state.hovered == Some(Action::Register);
                let style = match hovered {
                    true => Style::new(),
                    false => Style::new().dark_gray(),
                };
                Paragraph::new("Register")
                    .style(style)
                    .right_aligned()
                    .render(layout[1], buffer);

                state.hitboxes.push((layout[1], Action::Register));
            }

            Route::Home => todo!(),
            Route::Account => todo!(),
            Route::Trades => todo!(),
            Route::Config => todo!(),
        };

        block.render(area, buffer);
    }
}
