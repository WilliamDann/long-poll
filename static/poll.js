
// long polling client

let lastUpdate    = 0;
const messagesDiv = document.querySelector('#messages');
const messageForm = document.querySelector('#form');
const status      = document.querySelector('#status');

messageForm.addEventListener('submit', (event) => {
  event.preventDefault();

  const formData = new FormData(event.target);
  const message  = formData.get('text');
  if (!message)
      return alert("invalid message: empty");

  console.log("sending: '" + message + "'")
  fetch('/message', { method: 'POST', body: JSON.stringify({ text: formData.get("text") })});

  event.target.reset()
})

// post a message on the screen
function showMessage(data) {
  const container   = document.createElement('div')
  const msg         = document.createElement('strong')
  const time        = document.createElement('p')

  container.id   = data.Id
  msg.innerText  = data.Text;
  time.innerText = new Date(data.CreatedAt).toTimeString();

  container.appendChild(msg);
  container.appendChild(time);

  messagesDiv.appendChild(container);
}

// update messages
async function sync() {
  // fetch data
  status.innerText = 'fetching...';

  // parse data
  let response = await fetch(`/poll?lastUpdate=${lastUpdate}`, { method: "POST" })
  status.innerText = 'fetched';
  
  if (!response.ok) {
    status.innerText = 'failed';
    return
  }
  let data = await response.json();

  // update messages
  for (let message of data) {
    let elem = document.querySelector(`#${message.Id}`)
    if (!elem) {
      showMessage(message);
    } else {
      console.log(`skipped ${message}`)
    }
  }

  if (data.length == 0)
    lastUpdate = 0
  else
    lastUpdate = data[data.length-1].CreatedAt
  
  // re-request
  sync()
}

// start updates
sync()
