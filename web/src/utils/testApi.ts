// Quick API test utility
import axios from 'axios';

export async function testStepApi() {
  try {
    const response = await axios.get('http://localhost:8081/api/v1/workflow/steps');
    console.log('Direct axios test - Success:', response.data);
    return response.data;
  } catch (error: any) {
    console.error('Direct axios test - Failed:', {
      message: error.message,
      status: error.response?.status,
      data: error.response?.data,
    });
    throw error;
  }
}

// Test in browser console:
// import { testStepApi } from '@/utils/testApi'; testStepApi();
