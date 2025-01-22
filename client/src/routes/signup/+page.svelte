<script lang="ts">
  import FormElement from "../../components/FormElement.svelte"

  interface RequestData {
    username: string
    email: string
    password: string
  }
  interface ResponseData {
    success: boolean
    message: string
  }
  const formData: RequestData = {
      username: "",
      email: "",
      password: ""
  }
  let repassword: string = ""
  async function sendPostRequest(): Promise<void> {
    // TODO: environment variable
    const url = "http://localhost:3000/api/register"
    try {
      const response = await fetch(url, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(formData),
        credentials: 'include'
      })

      if (!response.ok) {
        throw new Error(`Failed to submit: ${response.statusText}`);
      }
      
      const result: ResponseData = await response.json()
      console.log("Successful: ", result)
    } catch (error) {
      console.error('Error: ', error)
    }
  }
  function handleSubmit() {
    // TODO: form validation
    if (formData.password == repassword) {
      sendPostRequest()
      console.log(formData)
    }
  }
</script>

<div class="w-screen h-screen flex flex-col space-y-4 justify-center items-center">
  <div class="text-white text-3xl">Sign-up</div>
  <form on:submit|preventDefault={handleSubmit} class="w-1/2 flex flex-col space-y-4 items-center">
    <FormElement 
      label="Username" 
      id="username" 
      minLength={2}   
      type="username" 
      required={true} 
      autoComplete="username"
      bind:value={formData.username}
    />
    <FormElement 
      label="Email Address" 
      id="email" 
      minLength={0}   
      type="email" 
      required={true} 
      autoComplete="email"
      bind:value={formData.email}
    />
    <FormElement 
      label="Password" 
      id="password" 
      minLength={8}   
      type="password" 
      required={true} 
      autoComplete="new-password"
      bind:value={formData.password}
    />
    <FormElement 
      label="Re-enter Password" 
      id="re-password" 
      minLength={8}   
      type="password" 
      required={true} 
      autoComplete="new-password"
      bind:value={repassword}
    />
    <button class="btn btn-blue">Sign-up</button>
  </form>
</div>
